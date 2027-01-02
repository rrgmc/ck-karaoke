package server

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/rrgmc/ck-karaoke/session"
	"github.com/rrgmc/ck-karaoke/webui"
)

// demoCookie marks a browser that is in the demo. Its value is this run's, so
// the app never starts in the demo: the app webviews keep session cookies
// across restarts.
const demoCookie = "ck_demo"

// pages is what serve needs from whatever answers the requests.
type pages interface {
	Handler() http.Handler
	BeginShutdown()
}

// withDemo serves the real pages, and beside them the same pages on a simulated
// machine to every browser that opened the demo. The two share nothing: the
// demo has its own song list and favorites, in a folder of its own that is
// emptied before each run's first use. A real session goes on meanwhile.
type withDemo struct {
	real   *webui.Server
	dir    string
	name   string
	logger *slog.Logger
	run    string

	mu       sync.Mutex
	closed   bool
	demo     *webui.Server
	handler  http.Handler
	app      *session.App
	stop     context.CancelFunc
	machineC chan struct{}
}

func newWithDemo(real *webui.Server, dir, name string, logger *slog.Logger) *withDemo {
	return &withDemo{real: real, dir: dir, name: name, logger: logger, run: rand.Text()}
}

func (d *withDemo) Handler() http.Handler {
	real := d.real.Handler()
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+webui.DemoStartPath, func(w http.ResponseWriter, r *http.Request) {
		if _, err := d.open(); err != nil {
			d.logger.Error("opening the demo", "error", err)
			http.Error(w, "the demo could not be opened", http.StatusInternalServerError)
			return
		}
		d.mark(w, d.run)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("POST "+webui.DemoStopPath, func(w http.ResponseWriter, r *http.Request) {
		d.mark(w, "")
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(demoCookie); err != nil || c.Value != d.run {
			real.ServeHTTP(w, r)
			return
		}
		// Favorites the other app sent are for the real ones, so looking at
		// them leaves the demo.
		if strings.HasSuffix(r.URL.Path, "/incoming") {
			d.mark(w, "")
			real.ServeHTTP(w, r)
			return
		}
		h, err := d.open()
		if err != nil {
			d.logger.Error("opening the demo", "error", err)
			d.mark(w, "")
			real.ServeHTTP(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
	return mux
}

// mark puts the browser in the demo, or takes it out for an empty run.
func (d *withDemo) mark(w http.ResponseWriter, run string) {
	c := &http.Cookie{
		Name:     demoCookie,
		Value:    run,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if run == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
	webui.ForgetBrowse(w)
}

// open returns the demo's pages, setting them up the first time.
func (d *withDemo) open() (http.Handler, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil, errors.New("the server is stopping")
	}
	if d.handler != nil {
		return d.handler, nil
	}

	app, err := session.OpenDemo(d.dir, d.name)
	if err != nil {
		return nil, err
	}
	srv, err := webui.New(app.Backend, app.Songs, app.Favorites, d.logger, webui.Options{})
	if err != nil {
		app.Songs.Close()
		app.Close()
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	d.machineC = make(chan struct{})
	go func() {
		defer close(d.machineC)
		app.Run(ctx, songHolder{srv})
	}()
	d.demo, d.app, d.stop = srv, app, cancel
	d.handler = srv.Handler()
	d.logger.Info("demo opened")
	return d.handler, nil
}

// BeginShutdown lets go of the event streams of both.
func (d *withDemo) BeginShutdown() {
	d.real.BeginShutdown()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	if d.demo != nil {
		d.demo.BeginShutdown()
	}
}

// Close ends the demo. The real pages are the caller's to close.
func (d *withDemo) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closed = true
	if d.demo == nil {
		return
	}
	d.stop()
	<-d.machineC
	d.demo.Close()
	if err := d.app.Close(); err != nil {
		d.logger.Warn("closing the demo's favorites", "error", err)
	}
	d.demo, d.handler = nil, nil
}
