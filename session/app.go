package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/demo"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/protocol"
	"github.com/rrgmc/ck-karaoke/queue/kmclient"
	"github.com/rrgmc/ck-karaoke/queue/remote"
	"github.com/rrgmc/ck-karaoke/updates"
)

// The backends a build can have.
const (
	// BackendUnit drives the karaoke unit over RakNet: CK Karaoke.
	BackendUnit = "unit"
	// BackendQueue drives a CK Queue Manager over its HTTP API: CK Queue
	// Remote.
	BackendQueue = "queue"
)

// Config says which app OpenApp opens, and where its files are.
type Config struct {
	// Backend is BackendUnit, the default, or BackendQueue.
	Backend string
	// Addr is the address of the unit or the queue manager. Empty means to
	// search for it.
	Addr string
	// DiscoverTimeout bounds one search. Zero uses the default.
	DiscoverTimeout time.Duration
	// Resolve searches for the unit. Nil uses client.Resolve, which broadcasts.
	Resolve Search
	// QueueSweep finds a queue manager by trying its port on every address of
	// SweepNetworks, or of this machine's networks when that is empty, and not
	// by mDNS.
	QueueSweep    bool
	SweepNetworks []*net.IPNet
	// SongDB and FavDB are the song list and the favorites database. The app's
	// other files go beside them.
	SongDB string
	FavDB  string
	// LastAddrFile remembers where the machine was last found. Empty remembers
	// nothing.
	LastAddrFile string
	// Name is what the unit shows beside songs queued here. Empty means the
	// host name, and a name saved on the Settings screen wins.
	Name string
	// UpdateCheck looks for a newer version once a day. It does nothing in a
	// build for an app store; see updates.Included.
	UpdateCheck bool
	// DNS lists the DNS servers for the update check, or is empty for the
	// system's.
	DNS    []string
	Logger *slog.Logger
}

// App is the parts of one app: the machine, the databases and the check for
// newer versions. It has no screen. Package server puts the web pages over it,
// and Session the steps of the native apps.
//
// Register the callbacks on Backend and Updates before Run.
type App struct {
	Backend flows.Backend
	// Songs is the song list there was at the start, or nil. The caller closes
	// it.
	Songs *catalog.DB
	// SongDB is where an arriving song list goes, and Fetch brings one. Both are
	// empty in the demo, which has its own.
	SongDB string
	Fetch  flows.SongListFetcher
	// Favorites is closed by Close.
	Favorites *favorites.DB
	// Updates is nil in a copy that does not check.
	Updates *updates.Checker
	// Title is the app's name.
	Title string
	// Name is what the unit shows beside songs queued here at the start, and
	// NameFile keeps a new one. NameFile is empty when there is no such name.
	Name     string
	NameFile string
	// Addr is the address the session starts on, or empty when none is known.
	Addr string
	// CloseTime is how long Run needs at most to close the session.
	CloseTime time.Duration

	pinned *atomic.Pointer[string]
	run    func(ctx context.Context)
	// onReached registers what to do each time the queue manager is reached.
	// Nil with another backend.
	onReached func(func())
	// restage checks the song list against the queue manager's.
	restage func(ctx context.Context)
}

// SongHolder holds the song list while the app runs.
type SongHolder interface {
	// Has reports whether there is one.
	Has() bool
	// Fetch downloads one and returns at once.
	Fetch()
}

func (c *Config) logger() *slog.Logger {
	if c.Logger == nil {
		return slog.Default()
	}
	return c.Logger
}

// StartAddr is the address the session starts on: the one the caller gave, or
// the one the machine was last found at, or empty when it has never been found.
func StartAddr(addr, lastAddrFile string) string {
	if addr != "" {
		return client.WithDefaultPort(addr)
	}
	if lastAddrFile == "" {
		return ""
	}
	return ReadAddr(lastAddrFile)
}

// OpenApp opens the files and prepares the machine. It contacts nothing: Run
// does.
//
// Nothing here waits for the machine. The song list and the favorites need
// none, and a search takes seconds.
func OpenApp(cfg Config) (*App, error) {
	switch cfg.Backend {
	case "", BackendUnit:
		return openUnit(cfg)
	case BackendQueue:
		return openQueue(cfg)
	}
	return nil, fmt.Errorf("unknown backend %q", cfg.Backend)
}

// open opens the databases, which both backends have.
func (cfg *Config) open(title string, app updates.App) (*App, error) {
	logger := cfg.logger()
	favs, err := favorites.Open(cfg.FavDB)
	if err != nil {
		return nil, err
	}
	a := &App{
		Songs: openSongs(cfg.SongDB, logger), SongDB: cfg.SongDB, Favorites: favs,
		Title: title, pinned: new(atomic.Pointer[string]),
	}
	if cfg.UpdateCheck && updates.Included {
		a.Updates = updates.New(updates.Options{
			App:    app,
			File:   filepath.Join(filepath.Dir(cfg.FavDB), "updates.json"),
			Logger: logger,
			DNS:    cfg.DNS,
		})
	}
	return a, nil
}

func openUnit(cfg Config) (*App, error) {
	logger := cfg.logger()
	a, err := cfg.open("CK Karaoke", updates.Karaoke)
	if err != nil {
		return nil, err
	}
	// Generated, not chosen: the device accepts any UUID.
	identity := protocol.NewIdentity()
	// The device tags each reserved song with the name of the session that added
	// it, so everything queued from here carries this one name.
	identity.Name = protocol.HostName()
	if cfg.Name != "" {
		identity.Name = protocol.CleanName(cfg.Name)
	}
	// A name set on the Settings screen wins over the default the port passes,
	// such as the phone's model.
	if cfg.SongDB != "" {
		a.NameFile = filepath.Join(filepath.Dir(cfg.SongDB), "name.txt")
		if name := flows.ReadName(a.NameFile); name != "" {
			identity.Name = name
		}
	}
	a.Name = identity.Name
	a.Addr = StartAddr(cfg.Addr, cfg.LastAddrFile)

	// The device is found by searching. Hardcoding an address only ever worked
	// on the network it was written on.
	search := cfg.Resolve
	if search == nil {
		search = func(ctx context.Context) (string, []client.Device, error) {
			return client.Resolve(ctx, "", cfg.DiscoverTimeout)
		}
	}
	dev := flows.NewDevice(a.Addr, identity, logger, nil)
	// A discovered address is searched for before the first dial, because it is
	// only remembered, and again whenever it stops answering. An address that
	// somebody typed stays.
	dev.SetResolver(a.stayOr(client.WithDefaultPort, DeviceResolver(search, cfg.LastAddrFile, logger)), true)
	if cfg.Addr != "" {
		a.pinned.Store(&cfg.Addr)
	}
	a.Backend, a.Fetch = flows.NewUnit(dev), flows.UnitSongList(dev)
	a.run = dev.Run
	a.CloseTime = client.CloseTimeout + time.Second
	return a, nil
}

func openQueue(cfg Config) (*App, error) {
	logger := cfg.logger()
	PromoteSongs(cfg.SongDB, logger)
	a, err := cfg.open("CK Queue Remote", updates.QueueRemote)
	if err != nil {
		return nil, err
	}
	if cfg.Addr != "" {
		a.Addr = remote.BaseURL(cfg.Addr)
	} else if addr := StartAddr("", cfg.LastAddrFile); addr != "" {
		a.Addr = remote.BaseURL(addr)
	}
	c := kmclient.New(a.Addr, &http.Client{Timeout: 10 * time.Second})
	backend := remote.New(c, logger)
	// Beside the song database, which every port puts in the app's own storage,
	// so the code entered in the app is kept with the rest.
	backend.UseTokenFile(filepath.Join(filepath.Dir(cfg.SongDB), "access.json"))
	backend.UseSingerFile(filepath.Join(filepath.Dir(cfg.SongDB), "singer.json"))
	backend.SetResolver(remote.Resolver(a.stayOr(remote.BaseURL, flows.Resolver(queueResolver(cfg, logger)))))
	if cfg.Addr != "" {
		a.pinned.Store(&cfg.Addr)
	}
	a.Backend = backend
	a.Fetch = func(ctx context.Context, path string, _ func(have, total int)) error {
		_, err := remote.SyncCatalogueTo(ctx, c, path, path)
		return err
	}
	a.run = backend.Run
	a.onReached = backend.OnReached
	a.restage = func(ctx context.Context) { stageSongs(ctx, c, cfg.SongDB, logger) }
	a.CloseTime = time.Second
	return a, nil
}

// stayOr is a search that stays with the address somebody typed, if there is
// one; see Pin.
func (a *App) stayOr(complete func(string) string, search flows.Resolver) flows.Resolver {
	return func(ctx context.Context, current string) (string, error) {
		if addr := a.pinned.Load(); addr != nil && *addr != "" {
			return complete(*addr), nil
		}
		return search(ctx, current)
	}
}

// Pin makes the app use the machine at addr and no other, also while it does
// not answer. An empty addr goes back to searching. It moves at once.
func (a *App) Pin(addr string) {
	if a.pinned == nil {
		return
	}
	a.pinned.Store(&addr)
	a.Search()
}

// Search looks for the machine again now.
func (a *App) Search() {
	if b, ok := a.link().(interface{ Search() }); ok {
		b.Search()
	}
}

// link is what holds the connection: the device session, or the backend itself.
func (a *App) link() any {
	if dev := flows.DeviceOf(a.Backend); dev != nil {
		return dev
	}
	return a.Backend
}

// pausable is a link that can close while the app is off the screen.
type pausable interface {
	Suspend()
	WaitSuspended(ctx context.Context) error
	Resume()
}

// Suspend closes the connection to the machine and keeps it closed until
// Resume. It waits until the machine has been told, or ctx ends.
func (a *App) Suspend(ctx context.Context) error {
	a.beginSuspend()
	return a.waitSuspended(ctx)
}

func (a *App) beginSuspend() {
	if l, ok := a.link().(pausable); ok {
		l.Suspend()
	}
}

func (a *App) waitSuspended(ctx context.Context) error {
	if l, ok := a.link().(pausable); ok {
		return l.WaitSuspended(ctx)
	}
	return nil
}

// Resume connects again after Suspend.
func (a *App) Resume() {
	if l, ok := a.link().(pausable); ok {
		l.Resume()
	}
}

// Run keeps the connection to the machine and checks for newer versions, until
// ctx ends and the session is closed. With a queue manager it also brings the
// song list, or checks the one there is. With a unit that is for the caller, in
// the backend's OnConnection.
//
// Ending ctx is what tells the session to close, but closing it is not instant:
// the unit has to be told, or it goes on showing a client connected until its
// own timeout expires. So wait for Run to return.
func (a *App) Run(ctx context.Context, songs SongHolder) {
	var work sync.WaitGroup
	defer work.Wait()
	if a.Updates != nil {
		work.Go(func() { a.Updates.Run(ctx) })
	}
	if a.onReached != nil {
		// Each time the queue manager is reached: fetch the song list if there
		// is none, or else check the one there is, once per run.
		var checked atomic.Bool
		a.onReached(func() {
			if !songs.Has() {
				songs.Fetch()
				return
			}
			if checked.Swap(true) {
				return
			}
			a.restage(ctx)
		})
	}
	a.run(ctx)
}

// Close closes the favorites. Call it after Run has returned.
func (a *App) Close() error { return a.Favorites.Close() }

// OpenDemo opens the demo: a simulated machine, with a song list and favorites
// of its own in dir, which it empties first. name is shown beside the songs
// queued here.
func OpenDemo(dir, name string) (*App, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	songDB := filepath.Join(dir, "song.db")
	favDB := filepath.Join(dir, "favorites.db")
	for _, old := range []string{songDB, favDB, favDB + "-wal", favDB + "-shm", favDB + "-journal"} {
		if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	if err := catalog.Create(songDB, "DEMO", demo.Songs()); err != nil {
		return nil, err
	}
	songs, err := catalog.Open(songDB)
	if err != nil {
		return nil, err
	}
	favs, err := favorites.Open(favDB)
	if err != nil {
		songs.Close()
		return nil, err
	}
	machine := demo.New(name)
	return &App{Backend: machine, Songs: songs, Favorites: favs, Title: "CK Karaoke", Name: name, run: machine.Run}, nil
}
