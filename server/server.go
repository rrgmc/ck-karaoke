// Package server assembles and runs the CK Karaoke web UI.
//
// It exists so the server can be started by something other than a command
// line. The desktop binary parses flags into a Config; the iOS app fills one in
// from Swift and calls Run on a goroutine, because iOS forbids exec and so
// cannot do what the Android wrapper does — ship this same server as a separate
// executable and fork it.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/session"
	"github.com/rrgmc/ck-karaoke/version"
	"github.com/rrgmc/ck-karaoke/webui"
)

// Config is everything the server needs. The zero value is not usable: SongDB
// and FavDB have no defaults here, because working them out from the location of
// the executable is a desktop idea — on a phone the binary lives in a read-only
// bundle and the caller knows where writable storage is.
type Config struct {
	// Backend is what the pages drive: BackendUnit, the default, or
	// BackendQueue. A port sets it when it is built; it is never the user's
	// choice, so the queue build has no way to reach the unit.
	Backend string

	// Addr is the device address, or with BackendQueue the queue manager's.
	// Empty means discover it.
	Addr string
	// DiscoverTimeout bounds discovery when Addr is empty.
	DiscoverTimeout time.Duration
	// Listen is the address to serve on.
	Listen string
	// SongDB is the song catalogue file. When it is missing, the web UI
	// downloads it over the first device session, or imports a copy.
	SongDB string
	// FavDB is the favorites database file.
	FavDB string
	// AllowFolderDelete permits deleting favorites folders, which cannot be
	// undone.
	AllowFolderDelete bool
	// SaveFile saves a file through the host's own dialog; see
	// webui.Options.SaveFile. Nil sends files to the browser as downloads.
	SaveFile func(name string, data []byte) (string, error)
	// OpenURL opens a link in the system's browser; see webui.Options.OpenURL.
	OpenURL func(url string)
	// PeerApp names the other app on this phone when it is installed, so the
	// favorites pages offer to send to it; see webui.Options.PeerApp. Only the
	// phone ports set it.
	PeerApp string
	// Name is what the device shows beside songs queued here. Empty means the
	// hostname.
	Name string
	// Verbose raises the default logger to debug level. Ignored when Logger is
	// set.
	Verbose bool

	// LastAddrFile remembers the address the device was last found at.
	//
	// Without it, switching the karaoke unit off stops the whole server coming up:
	// discovery finds nothing and Run gives up before it has even opened the
	// catalogue, so there is no browsing, no favorites and no UI — despite none of
	// those needing the device at all. With it, a later start falls back to the
	// remembered address, serves everything local straight away, and connects
	// whenever the unit comes back.
	//
	// Empty disables both the reading and the writing of it.
	LastAddrFile string

	// Logger receives everything the server has to say. Nil logs to stderr,
	// which is wrong on a phone — iOS passes a handler that writes to os_log.
	Logger *slog.Logger

	// Resolve finds the device. Nil uses client.Resolve, which broadcasts.
	//
	// iOS supplies client.Sweep instead: broadcast there needs an entitlement
	// Apple grants only on request, while plain unicast needs only the local
	// network prompt.
	Resolve func(ctx context.Context) (string, []client.Device, error)

	// Ready is called once the listener is open, before anything is served. It
	// receives the address being served on and the device that was found.
	//
	// Neither is known in advance: both phone apps bind to port 0 so that nothing
	// else on the WiFi can reach an unauthenticated remote control, and the device
	// address usually comes from discovery. This is how the caller learns both.
	Ready func(listen net.Addr, device string)

	// WaitForDevice is ignored.
	//
	// Deprecated: both backends serve at once and search in the background,
	// for as long as they run.
	WaitForDevice bool

	// QueueSweep finds a queue manager by trying port 8177 on every local
	// host rather than by mDNS. iOS sets it: mDNS from Go needs an entitlement
	// there. Android sets it too: Go cannot list the interfaces there, and
	// mDNS has none to join. Only BackendQueue reads it.
	QueueSweep bool

	// SweepNetworks are the networks QueueSweep walks, each this machine's
	// address and mask. Empty means the networks of this machine's interfaces.
	// Android passes its network, because Go cannot list the interfaces there.
	SweepNetworks []*net.IPNet

	// Searching is never called.
	//
	// Deprecated: the searching happens after the server is serving, and the
	// web UI shows it.
	Searching func()

	// Progress reports how much of the song catalogue has been downloaded.
	//
	// Deprecated: nothing calls it. The song list now downloads after the
	// server is serving, and the web UI shows the progress.
	Progress func(have, total int)

	// OnDevice hands over the session as soon as it exists, so a caller can
	// Suspend and Resume it. iOS needs that: it has no equivalent of Android's
	// foreground service, so the session has to be given up when the app stops
	// running and re-established when it comes back.
	OnDevice func(*webui.Device)

	// UpdateCheck looks for a newer version of the app on GitHub once a day,
	// and the pages tell about it. It does nothing in a build for an app store,
	// which leaves the check out; see updates.Included.
	UpdateCheck bool
	// DNS lists the DNS servers, as IP addresses, for the update check. Empty
	// means the system's. Android passes its network's, because Go cannot find
	// them there.
	DNS []string

	// Local is the time zone to run in. Nil leaves time.Local alone, which is
	// right on a desktop and wrong on both phones — see LocalZone, which is how
	// a caller builds this.
	Local *time.Location
}

// Run serves until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, cfg Config) error {
	logger := cfg.Logger
	if logger == nil {
		level := slog.LevelInfo
		if cfg.Verbose {
			level = slog.LevelDebug
		}
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	}

	// Before the first timestamp is written. Assigning a package-level variable
	// is a heavy-handed thing for a library to do, but this package is where the
	// application is assembled rather than a library the application uses — the
	// same reason everything else here lives in Run rather than in main — and
	// the alternative is threading a location through every caller that formats
	// a time.
	if cfg.Local != nil {
		time.Local = cfg.Local
		logger.Debug("time zone", "zone", cfg.Local.String())
	}
	logger.Info("CK Karaoke", "version", version.Version, "backend", cfg.backend())

	app, err := session.OpenApp(cfg.app(logger))
	if err != nil {
		return err
	}
	defer func() {
		if err := app.Close(); err != nil {
			logger.Warn("closing the favorites", "error", err)
		}
	}()
	logger.Info("favorites ready", "file", app.Favorites.Path(), "folderDelete", cfg.AllowFolderDelete)

	opts := webui.Options{
		AllowFolderDelete: cfg.AllowFolderDelete,
		SaveFile:          cfg.SaveFile,
		OpenURL:           cfg.OpenURL,
		AppName:           app.Title,
		PeerApp:           cfg.PeerApp,
		SongListPath:      app.SongDB,
		FetchSongList:     app.Fetch,
		NameFile:          app.NameFile,
		Updates:           app.Updates,
		OffersDemo:        cfg.backend() == BackendUnit,
	}
	if cfg.backend() == BackendQueue {
		opts.Accent = webui.AccentAmber
	}
	// webui.New registers its callbacks on the backend, and the session opens
	// only when app.Run starts below, so no update is missed.
	srv, err := webui.New(app.Backend, app.Songs, app.Favorites, logger, opts)
	if err != nil {
		if app.Songs != nil {
			app.Songs.Close()
		}
		return err
	}
	// The song list may arrive while serving, so it is the server's to hand
	// back rather than this function's.
	defer srv.Close()

	var site pages = srv
	if opts.OffersDemo {
		demo := newWithDemo(srv, filepath.Join(filepath.Dir(cfg.FavDB), "demo"), app.Name, logger)
		defer demo.Close()
		site = demo
	}
	if dev := flows.DeviceOf(app.Backend); dev != nil && cfg.OnDevice != nil {
		cfg.OnDevice(dev)
	}

	// Closed when the session has finished closing itself. Without waiting for
	// it the process could exit first, and the unit would go on showing a client
	// connected until its own timeout expired, which main's SIGTERM handling
	// exists to prevent. It matters on Android, which stops the server every
	// time the phone has been away from it for ten minutes.
	done := make(chan struct{})
	go func() {
		defer close(done)
		app.Run(ctx, songHolder{srv})
	}()
	return serve(ctx, cfg, logger, site, app.Addr, done, app.CloseTime)
}

// app is the part of the configuration that says what to open.
func (c Config) app(logger *slog.Logger) session.Config {
	return session.Config{
		Backend: c.backend(), Addr: c.Addr, DiscoverTimeout: c.DiscoverTimeout, Resolve: c.Resolve,
		QueueSweep: c.QueueSweep, SweepNetworks: c.SweepNetworks,
		SongDB: c.SongDB, FavDB: c.FavDB, LastAddrFile: c.LastAddrFile,
		Name: c.Name, UpdateCheck: c.UpdateCheck, DNS: c.DNS, Logger: logger,
	}
}

// songHolder is the pages' song list, for session.App.Run.
type songHolder struct{ srv *webui.Server }

func (h songHolder) Has() bool { return h.srv.Catalogue() != nil }
func (h songHolder) Fetch()    { h.srv.FetchSongList() }

// The backends a build can have; see package session.
const (
	BackendUnit  = session.BackendUnit
	BackendQueue = session.BackendQueue
)

func (c Config) backend() string {
	if c.Backend == "" {
		return BackendUnit
	}
	return c.Backend
}

// serve listens, reports the address through cfg.Ready, and serves srv until
// ctx ends. It then shuts down and waits up to closeWait for sessionDone, so
// the backend's session is closed before the caller returns.
func serve(ctx context.Context, cfg Config, logger *slog.Logger, srv pages, device string,
	sessionDone <-chan struct{}, closeWait time.Duration) error {
	httpSrv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// No WriteTimeout: the event stream is meant to stay open.
	}

	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", cfg.Listen, err)
	}

	if cfg.Ready != nil {
		cfg.Ready(ln.Addr(), device)
	}

	// Without this the event streams hold the server open until the shutdown
	// deadline expires, and a clean stop reports a timeout.
	httpSrv.RegisterOnShutdown(srv.BeginShutdown)

	errc := make(chan error, 1)
	go func() { errc <- httpSrv.Serve(ln) }()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := httpSrv.Shutdown(shutdownCtx)
		select {
		case <-sessionDone:
		case <-time.After(closeWait):
			logger.Warn("the session did not close in time")
		}
		return err
	}
}

// Environment variables the phone wrappers set before the server starts; see
// LocalZone.
const (
	EnvZoneName   = session.EnvZoneName
	EnvZoneOffset = session.EnvZoneOffset
)

// LocalZone builds the time zone the wrapper says it is in, or nil if it said
// nothing. Pass it to Config.Local. See session.LocalZone.
func LocalZone(getenv func(string) string) *time.Location { return session.LocalZone(getenv) }
