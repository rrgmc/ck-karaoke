package webui

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/updates"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// Server is the web UI.
type Server struct {
	dev Backend
	// songs is the song list, nil until one is loaded; see songlist.go.
	songs atomic.Pointer[catalog.DB]
	// songListPath is where a downloaded or imported song list is written,
	// or empty when the caller offers neither.
	songListPath string
	// nameFile keeps the session name set on the Settings page, or is empty
	// when the name cannot be changed there.
	nameFile string
	// fetchSongList brings a song list from the backend; see FetchSongList.
	fetchSongList SongListFetcher
	listMu        sync.Mutex
	// fetches counts song list downloads under way, and closing stops new
	// ones; see Close.
	fetches   sync.WaitGroup
	closing   bool
	listState songListState
	favs      *favorites.DB
	logger    *slog.Logger
	// allowFolderDelete gates folder deletion, which is the one irreversible
	// action in the UI and is off unless the operator asked for it.
	allowFolderDelete bool
	saveFile          func(name string, data []byte) (string, error)
	openURL           func(url string)
	appName           string
	accent            string
	// peerApp names the other app on this phone that favorites can be sent
	// to, or is empty. incoming holds a backup sent from it.
	peerApp  string
	incoming incoming
	// offersDemo shows the button that opens the demo.
	offersDemo bool
	// updates checks for newer versions, or is nil when this copy does not.
	updates *updates.Checker
	// tmpl is the English template set, and byLang holds one set per language.
	// Each set binds its own "t" function, so a template translates without the
	// language having to be threaded through every piece of data it is given.
	tmpl   *template.Template
	byLang map[i18n.Lang]*template.Template
	hub    *hub
	// defaultLan is the language a first-time visitor sees. Resolved from the
	// catalogue by name rather than hardcoded, since the ids come from the
	// device's own table.
	defaultLan atomic.Int64
	// stopping is closed when shutdown begins, so the event streams let go of
	// their connections.
	stopping chan struct{}
	stopOnce sync.Once
	// refreshing guards against piling up queue requests, which take about two
	// seconds each.
	refreshing atomic.Bool
	// runID identifies this run of the server. The ⋯ toggle's cookie carries
	// it, so the toggle starts off each time the app starts.
	runID string
}

// DefaultLanguage is what the language filter starts on. The catalogue is
// mostly Portuguese, but the filter opening on one language rather than all of
// them is the point: eleven thousand songs in a language you do not sing is a
// worse starting page than two thousand in one you do.
const DefaultLanguage = "English"

// Options are the settings that are not wiring.
type Options struct {
	// AllowFolderDelete enables deleting favorites folders. Off by default:
	// every client is unauthenticated by design, and deletion cannot be undone.
	AllowFolderDelete bool

	// SaveFile, if set, saves a file through the host's own dialog instead of
	// sending it to the browser as a download. It returns where the file went,
	// or "" if the user cancelled.
	//
	// For hosts whose web view has no download handling of its own, such as the
	// desktop port's. The phone ports handle the download header natively and
	// leave this nil.
	SaveFile func(name string, data []byte) (string, error)

	// OpenURL, if set, opens a link that leaves the app in the system's
	// browser. For hosts whose web view cannot open target="_blank" links, such
	// as the desktop port's. The phone ports catch those links themselves and
	// leave this nil.
	OpenURL func(url string)

	// AppName names the build in the window title and the web app manifest.
	// Empty means "CK Karaoke".
	AppName string

	// Accent picks the accent colour, to match the build's icon: AccentAmber,
	// or empty for the default teal.
	Accent string

	// SongListPath is where the song list is written when it is downloaded
	// or imported from a file. Both happen only while New was given no song
	// list. Empty offers neither.
	SongListPath string

	// FetchSongList downloads the song list. Nil, with the unit backend, means
	// over the device session.
	FetchSongList SongListFetcher

	// NameFile keeps the name the unit shows beside songs queued from this
	// app, as set on the Settings page; see ReadName. Empty hides the setting.
	// Only the unit backend uses it.
	NameFile string

	// OffersDemo shows a button that opens the demo, with a POST to
	// DemoStartPath. The caller serves that path and DemoStopPath; see
	// ForgetBrowse.
	OffersDemo bool

	// Updates checks for newer versions of the app. The pages show what it
	// finds, and Settings its switch. Nil leaves both out. The caller runs it.
	Updates *updates.Checker

	// PeerApp names the other app on this phone, CK Karaoke or CK Queue
	// Remote, when it is installed. The favorites pages then offer to send a
	// folder or a backup to it through a ckpeer: link, which the phone port
	// handles. Empty hides those links.
	PeerApp string
}

// The paths that open and leave the demo. They belong to whoever serves the
// real pages and the demo's side by side, not to a Server.
const (
	DemoStartPath = "/demo/start"
	DemoStopPath  = "/demo/stop"
)

// AccentAmber is CK Queue Remote's accent colour. app.css defines it.
const AccentAmber = "amber"

// New builds a Server and registers its callbacks on the backend. The backend
// must be run separately.
func New(dev Backend, songs *catalog.DB, favs *favorites.DB, logger *slog.Logger, opts Options) (*Server, error) {
	byLang := map[i18n.Lang]*template.Template{}
	for _, lang := range i18n.Supported {
		tmpl, err := parseTemplates(lang)
		if err != nil {
			return nil, fmt.Errorf("parsing templates: %w", err)
		}
		byLang[lang] = tmpl
	}
	srv := &Server{
		dev: dev, favs: favs, logger: logger,
		songListPath:  opts.SongListPath,
		fetchSongList: opts.FetchSongList,
		nameFile:      opts.NameFile,
		tmpl:          byLang[i18n.English], byLang: byLang,
		hub: newHub(), stopping: make(chan struct{}),
		allowFolderDelete: opts.AllowFolderDelete,
		saveFile:          opts.SaveFile,
		openURL:           opts.OpenURL,
		appName:           opts.AppName,
		accent:            opts.Accent,
		peerApp:           opts.PeerApp,
		offersDemo:        opts.OffersDemo,
		updates:           opts.Updates,
		runID:             rand.Text(),
	}
	if srv.appName == "" {
		srv.appName = "CK Karaoke"
	}
	if unit, ok := dev.(unitBackend); ok && srv.fetchSongList == nil {
		srv.fetchSongList = unitFetcher(unit.dev)
	}
	if songs != nil {
		srv.songs.Store(songs)
		srv.defaultLan.Store(int64(songs.LanTypeNamed(context.Background(), DefaultLanguage)))
	}
	if dev != nil {
		dev.OnStatus(srv.PublishStatus)
		dev.OnQueue(srv.PublishQueue)
		srv.watchConnection(dev)
	}
	if srv.updates != nil {
		srv.updates.OnChange(srv.publishUpdate)
	}
	return srv, nil
}

// BeginShutdown releases the event streams.
//
// http.Server.Shutdown waits for active connections to become idle, and an SSE
// connection never does — it is meant to stay open. So shutdown always ran to
// its deadline and reported "context deadline exceeded", which reads as a fault
// when it was only a stream doing its job. Wired to RegisterOnShutdown, the
// streams close themselves and shutdown finishes at once.
func (s *Server) BeginShutdown() {
	s.stopOnce.Do(func() { close(s.stopping) })
}

// Close ends the server's background work, waits for a song list download
// under way to stop, and closes the song list. Call it once the HTTP server
// has stopped serving.
func (s *Server) Close() {
	s.BeginShutdown()
	s.listMu.Lock()
	s.closing = true
	s.listMu.Unlock()
	s.fetches.Wait()
	if db := s.cat(); db != nil {
		db.Close()
	}
}

// AllowFolderDelete reports whether the delete control should be offered.
func (s *Server) AllowFolderDelete() bool { return s.allowFolderDelete }

// PublishStatus pushes new playback state to every connected browser. New
// wires it to the backend's status callback.
//
// Nothing is rendered when nobody is subscribed. The device pushes state about
// every 1.5s and this is not a cheap callback — playerData looks the song up in
// SQLite and the template is executed in full — so a server with no page open
// was doing that forty times a minute for no reader. The cost of being wrong is
// only that a page opening in the next 1.5s misses one replay from hub.latest,
// and it does not need one: every page renders the player server-side on load.
//
// This says nothing about a phone whose screen is off. A paused WebView holds
// its stream open and still counts here; what stops the work there is the app
// giving the session up, in ServerService.appBackgrounded.
func (s *Server) PublishStatus(st *Status) {
	if s.hub.count() == 0 {
		return
	}
	s.publish(eventPlayer, "_player.html", s.playerData(st))
}

// watchConnection wires the backend's up/down transitions to notifications, so
// a dropped session announces itself instead of quietly failing every button.
func (s *Server) watchConnection(dev Backend) {
	dev.OnConnection(func(online bool, reason error) {
		// The banner is part of the page shell, so without this it only changed
		// on a full reload — it would sit there saying "unreachable" long after
		// the device came back.
		s.publishBanner(online, reason)
		s.publishConn(online)

		switch {
		case online:
			s.notify(toastGood, "Device connected")
			if _, ok := s.dev.(unitBackend); ok {
				s.FetchSongList()
			}
		case errors.Is(reason, client.ErrBusy):
			// Worth spelling out: the usual cause is another
			// remote still holding the single connection slot.
			s.notify(toastBad, "Device is busy — it allows one connection at a time. Close any other remote.")
		case errors.Is(reason, ErrAway):
			s.notify(toastWarn, "The karaoke machine is not connected to the queue manager.")
		case errors.Is(reason, ErrQueueManager):
			s.notify(toastWarn, "Queue manager unreachable — retrying")
		case errors.Is(reason, ErrNoDevice), errors.Is(reason, ErrNoQueueManager):
			// The banner already says the app is looking; a toast on top
			// of it on every start with no device nearby is noise.
		case reason != nil:
			s.notify(toastWarn, "Device unreachable — retrying")
		default:
			s.notify(toastWarn, "Device disconnected — reconnecting")
		}
	})
}

// publishBanner pushes the connection banner to every open page.
func (s *Server) publishBanner(online bool, reason error) {
	s.publish(eventBanner, "_banner.html", bannerData{
		Online:     online,
		DeviceAddr: s.dev.Addr(),
		Reason:     offlineReason(reason),
	})
}

// publishConn updates the session indicator in the tab bar.
func (s *Server) publishConn(online bool) {
	s.publish(eventConn, "_conn.html", online)
}

// Why the device is unavailable, for the banner to put into words.
const (
	reasonBusy         = "busy"
	reasonUnreachable  = "unreachable"
	reasonAway         = "away"
	reasonQueueManager = "queue-manager"
	reasonSearching    = "searching"
	// reasonSearchingQueue is reasonSearching for the queue manager.
	reasonSearchingQueue = "searching-queue"
)

// offlineReason classifies a dial failure, so the banner can say "busy" rather
// than a generic "offline".
func offlineReason(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, client.ErrBusy):
		return reasonBusy
	case errors.Is(err, ErrAway):
		return reasonAway
	case errors.Is(err, ErrQueueManager):
		return reasonQueueManager
	case errors.Is(err, ErrNoDevice):
		return reasonSearching
	case errors.Is(err, ErrNoQueueManager):
		return reasonSearchingQueue
	default:
		return reasonUnreachable
	}
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", staticHandler())
	mux.HandleFunc("GET /manifest.json", s.manifest)

	mux.HandleFunc("GET /{$}", s.browse)
	mux.HandleFunc("GET /now", s.now)
	mux.HandleFunc("GET /queue", s.queuePage)
	mux.HandleFunc("GET /reset", s.reset)
	// Kept so old links and bookmarks to the catalogue search still work.
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		target := "/"
		if raw := r.URL.RawQuery; raw != "" {
			target += "?" + raw
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
	})

	mux.HandleFunc("GET /songlist/import", s.songListImportPage)
	mux.HandleFunc("POST /songlist/import", s.songListImport)
	mux.HandleFunc("GET /songlist/song.db", s.songListExport)

	mux.HandleFunc("GET /events", s.serveSSE)
	mux.HandleFunc("GET /fragment/player", s.playerFragment)
	mux.HandleFunc("GET /fragment/queue", s.queueFragment)

	mux.HandleFunc("GET /favorites/sheet/close", s.sheetClose)
	mux.HandleFunc("GET /favorites/sheet/{song}", s.sheet)
	mux.HandleFunc("POST /favorites/toggle/{folder}/{song}", s.toggleFavorite)
	mux.HandleFunc("POST /favorites/folders", s.createFolder)
	mux.HandleFunc("POST /favorites/folders/{id}/rename", s.renameFolder)
	mux.HandleFunc("POST /favorites/folders/{id}/remove/{song}", s.removeFavorite)
	mux.HandleFunc("POST /favorites/folders/{id}/delete", s.deleteFolder)

	// Always one folder, named in the path, and always one side of the exchange
	// at a time. Sync is reachable only from inside a folder: that is what
	// removes the "which folder?" question from both ends of it.
	// A folder sent from the other app on this phone. It names no folder here,
	// so the page asks which one to add it to.
	mux.HandleFunc("GET /favorites/sync/incoming", s.folderIncoming)
	mux.HandleFunc("POST /favorites/sync/incoming", s.folderIncomingMerge)

	mux.HandleFunc("GET /favorites/sync/{folder}", s.syncChoose)
	mux.HandleFunc("GET /favorites/sync/{folder}/send", s.syncSend)
	mux.HandleFunc("GET /favorites/sync/{folder}/receive", s.syncReceive)
	mux.HandleFunc("POST /favorites/sync/{folder}/receive", s.syncScanned)
	mux.HandleFunc("POST /favorites/sync/{folder}/merge", s.syncMerge)
	mux.HandleFunc("GET /favorites/qr/{folder}", s.favoritesQR)

	// Backup is the whole database rather than one folder, so unlike sync it
	// hangs off nothing and is reachable from the folder list. Plain navigations,
	// not htmx: the export is a file the browser has to be allowed to save, and
	// an htmx swap would eat it.
	mux.HandleFunc("GET /favorites/backup", s.backupChoose)
	mux.HandleFunc("GET /favorites/backup.xml", s.backupExport)
	mux.HandleFunc("GET /favorites/backup/import", s.backupImport)
	mux.HandleFunc("POST /favorites/backup/import", s.backupRestore)

	// A backup sent from the other app on this phone. The port posts the file
	// and then opens the confirm page; nothing is added until it is confirmed.
	mux.HandleFunc("POST /favorites/backup/incoming", s.backupIncomingPost)
	mux.HandleFunc("GET /favorites/backup/incoming", s.backupIncoming)
	mux.HandleFunc("POST /favorites/backup/incoming/import", s.backupIncomingImport)
	mux.HandleFunc("POST /favorites/backup/incoming/cancel", s.backupIncomingCancel)

	mux.HandleFunc("POST /queue/{entry}/{action}", s.entryAction)

	mux.HandleFunc("GET /mine", s.minePage)
	mux.HandleFunc("GET /fragment/mine", s.mineFragment)
	mux.HandleFunc("POST /mine/name", s.setName)
	mux.HandleFunc("POST /mine/{id}/withdraw", s.withdraw)

	mux.HandleFunc("GET /host", s.hostPage)
	mux.HandleFunc("GET /fragment/host", s.hostFragment)
	mux.HandleFunc("POST /host/{action}", s.hostAction)

	mux.HandleFunc("GET /setup", s.setupPage)
	mux.HandleFunc("POST /setup/code", s.enterCode)
	mux.HandleFunc("POST /setup/forget", s.forgetCode)
	mux.HandleFunc("POST /setup/name", s.setSessionName)

	mux.HandleFunc("POST /updates/check", s.checkForUpdate)
	mux.HandleFunc("POST /updates/enabled", s.enableUpdates)
	mux.HandleFunc("POST /updates/later", s.hideUpdate)
	mux.HandleFunc("POST /updates/skip", s.skipUpdate)

	mux.HandleFunc("POST /open", s.openOutside)
	mux.HandleFunc("POST /language", s.setLanguage)
	mux.HandleFunc("POST /control/{action}", s.control)
	mux.HandleFunc("POST /song/{id}/{action}", s.songAction)

	return logRequests(s.logger, mux)
}

// catalogue returns the song database's metadata, or a zero value when none is
// loaded.
func (s *Server) catalogue() catalog.Info {
	if s.cat() == nil {
		return catalog.Info{}
	}
	return s.cat().Info()
}

// langOf is the language to answer a request in: the one picked on this device,
// if any, or else the best match for what the browser asks for. The phone and
// desktop web views send the system's languages, so by default the app follows
// the device it runs on.
func langOf(r *http.Request) i18n.Lang {
	if lang := recallLang(r); lang != "" {
		return lang
	}
	return i18n.Match(r.Header.Get("Accept-Language"))
}

// templates returns the template set for a language. A Server built without
// byLang, as some tests do, falls back to the English set.
func (s *Server) templates(lang i18n.Lang) *template.Template {
	if t, ok := s.byLang[lang]; ok {
		return t
	}
	return s.tmpl
}

// render executes one template to a string.
func (s *Server) render(lang i18n.Lang, name string, data any) (string, error) {
	var buf bytes.Buffer
	if err := s.templates(lang).ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// publish renders a template for every language with a page open and pushes
// it to the browsers. A failed render is logged and that language skipped.
func (s *Server) publish(event, name string, data any) {
	s.hub.publish(event, func(lang i18n.Lang) string {
		html, err := s.render(lang, name, data)
		if err != nil {
			s.logger.Error("rendering an update", "template", name, "error", err)
			return ""
		}
		return html
	})
}

// page renders a full page, or just the named fragment when htmx asked for one.
func (s *Server) page(w http.ResponseWriter, r *http.Request, name string, data pageData) {
	data.Lang = langOf(r)
	data.Online = s.dev.Online()
	data.DeviceAddr = s.dev.Addr()
	data.OfflineReason = offlineReason(s.dev.LastError())
	if q := s.dev.Queue(); q != nil {
		data.QueueCount = q.Total
	}
	if s.cat() != nil {
		data.Catalogue = s.cat().Info()
	}
	data.Nav = navFor(r.URL.Path)
	data.AppName = s.appName
	data.Accent = s.accent
	data.PeerApp = s.peerApp
	data.Update = s.updateNotice()
	data.OpensOutside = s.openURL != nil
	_, data.HasSetup = s.setup()
	data.Caps = s.caps()
	_, data.HasHost = s.host()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", data.Lang.Tag())
	if err := s.templates(data.Lang).ExecuteTemplate(w, name, data); err != nil {
		s.logger.Error("rendering page", "template", name, "error", err)
	}
}

// fragment writes one htmx fragment.
func (s *Server) fragment(w http.ResponseWriter, r *http.Request, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates(langOf(r)).ExecuteTemplate(w, name, data); err != nil {
		s.logger.Error("rendering fragment", "template", name, "error", err)
	}
}

// fail reports a problem to the user as a small banner htmx can swap in, rather
// than a bare HTTP error the UI would have to handle specially.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrOffline) {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<div class="alert alert-danger py-2 my-2">%s</div>`,
		template.HTMLEscapeString(errorText(langOf(r), err)))
}

func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json")
	// The icons are hashed like every other asset, so the URLs are built rather
	// than written out. An empty list here is what stopped this being installable
	// as a home-screen app at all.
	name := s.appName
	if name == "" {
		name = "CK Karaoke"
	}
	fmt.Fprintf(w, `{
  "name": %q,
  "short_name": %q,
  "start_url": "/",
  "display": "standalone",
  "background_color": "#ffffff",
  "theme_color": "#ffffff",
  "icons": [
    {"src": %q, "sizes": "192x192", "type": "image/png", "purpose": "any"},
    {"src": %q, "sizes": "512x512", "type": "image/png", "purpose": "any"}
  ]
}`, name, name, assetURL("icon-192.png"), assetURL("icon-512.png"))
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The event stream is long-lived; logging its start and end is noise.
		if r.URL.Path == "/events" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Debug("request", "method", r.Method, "path", r.URL.Path,
			"took", time.Since(start).Round(time.Millisecond))
	})
}

func navFor(path string) string {
	switch {
	case strings.HasPrefix(path, "/now"):
		return "now"
	case strings.HasPrefix(path, "/queue"):
		return "queue"
	case strings.HasPrefix(path, "/setup"):
		return "setup"
	case strings.HasPrefix(path, "/mine"):
		return "mine"
	case strings.HasPrefix(path, "/host"):
		return "host"
	default:
		return "browse"
	}
}
