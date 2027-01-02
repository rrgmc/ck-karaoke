// Package session is a whole app without a socket: the machine, the song list,
// the favorites, the demo and the preferences, for a native screen to draw.
//
// Open opens the data folder and starts to look for the machine. The methods of
// Session are the steps of the app, each answering with a plain result, and
// Next tells what changed. Close ends everything.
//
// Every failure is a *flows.Error: a code, and the sentence to show. Results
// are plain structs with json tags, as in package flows, so they cross a border
// to Swift or Kotlin as JSON. They are in the language of the session.
//
// Package server assembles the web pages from the same parts; see App.
package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Options says which app to open, and what only the platform knows.
type Options struct {
	// Backend is BackendUnit, the default, or BackendQueue. It is fixed when an
	// app is built, and never the person's choice.
	Backend string `json:"backend"`
	// Dir is the app's data folder. It is made when it is not there. Two
	// sessions never share one.
	Dir string `json:"dir"`
	// Languages are the device's, best first, such as "pt-BR".
	Languages []string `json:"languages"`
	// Name is what the unit shows beside songs queued here, such as the phone's
	// model. Empty means the host name.
	Name string `json:"name"`
	// Address is where the machine is, for a developer. The app searches when
	// it is empty, and an address typed in the app wins.
	Address string `json:"address"`
	// Sweep searches by trying every address of the local networks. iOS needs
	// it, and so does the queue app on Android. Networks are the ones to try,
	// each this device's address and prefix, where Go cannot list them.
	Sweep    bool     `json:"sweep"`
	Networks []string `json:"networks"`
	// UpdateCheck looks for a newer version once a day. It does nothing in a
	// build for an app store, nor on iOS. DNS lists the DNS servers for it, as
	// IP addresses, where Go cannot find the system's.
	UpdateCheck bool     `json:"update_check"`
	DNS         []string `json:"dns"`
	// AllowFolderDelete lets the app delete a folder with its songs.
	AllowFolderDelete bool `json:"allow_folder_delete"`
	// Verbose logs more, and with addresses in it. It is for a developer. Package
	// ports/native makes the Logger by it.
	Verbose bool `json:"verbose"`

	// TimeZone is the name of the device's time zone, and TimeZoneOffset its
	// seconds east of UTC, for a phone, where Go finds neither. They are set for
	// the whole program. An empty name changes nothing; see LocalZone.
	TimeZone       string `json:"time_zone"`
	TimeZoneOffset int    `json:"time_zone_offset"`

	// Logger receives everything there is to say. Nil says nothing.
	Logger *slog.Logger `json:"-"`
	// Resolve replaces the search for the unit, for a test.
	Resolve Search `json:"-"`
	// Fetch replaces the download of the song list, for a test.
	Fetch flows.SongListFetcher `json:"-"`
}

// Session is one running app. Its methods may be called from any goroutine.
type Session struct {
	opts   Options
	logger *slog.Logger
	prefs  *preferences
	out    *outbox
	real   *side

	// ctx ends when the session closes.
	ctx    context.Context
	cancel context.CancelFunc
	// calls counts the steps under way, which Close waits for.
	calls  sync.WaitGroup
	ended  chan struct{}
	endErr error

	// opening makes one demo at a time.
	opening sync.Mutex
	// pausing keeps what Suspend and Resume do to the connection in the order
	// in which they set paused.
	pausing sync.Mutex

	mu          sync.Mutex
	closed      bool
	lang        i18n.Lang
	showActions bool
	demo        *side
	inDemo      bool
	// paused is set by Suspend, and returning from Resume until the machine
	// answers again. Neither is worth a notice.
	paused    bool
	returning bool
	// told is the newest state of each kind that Next returned.
	told   map[Kind]any
	notice func(i18n.Lang) (flows.Said, bool)
}

// Open opens the data folder and starts the app. It does not wait for the
// machine: browsing and the favorites need none.
func Open(opts Options) (*Session, error) {
	lang := i18n.Match(opts.Languages...)
	s, err := open(opts, lang)
	if err != nil {
		return nil, flows.Fail(lang, err)
	}
	return s, nil
}

func open(opts Options, lang i18n.Lang) (*Session, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if opts.Dir == "" {
		return nil, errors.New("the session needs a data folder")
	}
	networks, err := client.ParseNetworks(strings.Join(opts.Networks, ","))
	if err != nil {
		return nil, err
	}
	for _, server := range opts.DNS {
		if net.ParseIP(server) == nil {
			return nil, fmt.Errorf("the DNS server %q is not an IP address", server)
		}
	}
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("making the data folder: %w", err)
	}
	if zone := opts.zone(); zone != nil {
		time.Local = zone
	}

	prefs := readPreferences(opts.Dir, logger)
	if chosen := prefs.get().Language; chosen != "" {
		lang = chosen
	}
	cfg := Config{
		Backend: opts.Backend, Addr: opts.Address, Name: opts.Name,
		SongDB: filepath.Join(opts.Dir, "song.db"), FavDB: filepath.Join(opts.Dir, "favorites.db"),
		LastAddrFile: filepath.Join(opts.Dir, LastAddrName(opts.Backend)),
		QueueSweep:   opts.Sweep, SweepNetworks: networks, Resolve: opts.Resolve,
		UpdateCheck: opts.UpdateCheck, DNS: opts.DNS, Logger: logger,
	}
	if typed := prefs.get().Address; typed != "" {
		cfg.Addr = typed
	}
	if cfg.Resolve == nil && opts.Sweep {
		cfg.Resolve = func(ctx context.Context) (string, []client.Device, error) {
			return client.ResolveSweep(ctx, "", client.DefaultSweepTimeout)
		}
	}
	app, err := OpenApp(cfg)
	if err != nil {
		return nil, err
	}
	if opts.Fetch != nil {
		app.Fetch = opts.Fetch
	}

	s := &Session{opts: opts, logger: logger, prefs: prefs, out: newOutbox(), lang: lang,
		told: map[Kind]any{}, ended: make(chan struct{})}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.real = s.newSide(app)
	s.real.place = prefs.get().Place
	if app.Updates != nil {
		app.Updates.OnChange(func() { s.real.mark(KindUpdateNotice) })
	}
	s.out.put(everything...)
	s.real.start()
	return s, nil
}

// zone is the time zone to change to, or nil to leave the one there is. The same
// one is not set again, because other goroutines read it.
func (o Options) zone() *time.Location {
	if o.TimeZone == "" {
		return nil
	}
	zone := LocalZone(func(name string) string {
		if name == EnvZoneName {
			return o.TimeZone
		}
		return strconv.Itoa(o.TimeZoneOffset)
	})
	name, offset := time.Now().Zone()
	if zone != nil && name == o.TimeZone && offset == o.TimeZoneOffset {
		return nil
	}
	return zone
}

// LastAddrName is the file, in the data folder, that remembers where the
// machine was last found.
func LastAddrName(backend string) string {
	if backend == BackendQueue {
		return "queue-manager.addr"
	}
	return "device.addr"
}

// Close ends the session. It returns when every step has ended and the session
// to the unit is closed, which takes about a second, so that the unit keeps no
// place for an app that has gone.
func (s *Session) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		<-s.ended
		return s.endErr
	}
	s.closed = true
	s.mu.Unlock()

	s.cancel()
	s.real.songs.Stop()
	s.calls.Wait()
	// A step that was under way may have opened the demo.
	s.mu.Lock()
	sides := []*side{s.real}
	if s.demo != nil {
		sides = append(sides, s.demo)
	}
	s.mu.Unlock()
	var errs []error
	for _, d := range sides {
		errs = append(errs, d.close())
	}
	s.endErr = errors.Join(errs...)
	close(s.ended)
	return s.endErr
}

// Suspend closes the connection to the machine, for an app that leaves the
// screen. It returns at once. WaitSuspended says when the phone may freeze the
// app. Resume undoes it, also while the connection still closes.
func (s *Session) Suspend() {
	s.pausing.Lock()
	defer s.pausing.Unlock()
	s.mu.Lock()
	s.paused = true
	s.mu.Unlock()
	s.real.app.beginSuspend()
}

// WaitSuspended waits, after Suspend, until the machine has been told. A phone
// may freeze the app after that, and the unit keeps no place for it. It takes
// about a second, and three when the unit does not answer.
func (s *Session) WaitSuspended(ctx context.Context) error {
	return act(ctx, s, func(c *call) error { return s.real.app.waitSuspended(c.ctx) })
}

// Resume connects again after Suspend. It returns at once.
func (s *Session) Resume() {
	s.pausing.Lock()
	defer s.pausing.Unlock()
	s.mu.Lock()
	if s.paused {
		s.paused, s.returning = false, true
	}
	s.mu.Unlock()
	s.real.app.Resume()
}

// ScreenOpened asks the queue manager again what this app may do and who waits.
// It tells nobody when its owner changes an access level, so call this when a
// screen that shows them opens. Next tells what differs.
func (s *Session) ScreenOpened() { s.active().ask() }

func (s *Session) active() *side {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeLocked()
}

func (s *Session) activeLocked() *side {
	if s.inDemo {
		return s.demo
	}
	return s.real
}

func (s *Session) language() i18n.Lang {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lang
}

func (s *Session) closedError() error { return flows.Fail(s.language(), flows.ErrClosed) }

// call is one step under way: the steps of package flows over the machine in
// use, and a context that ends with the session.
type call struct {
	flows.Flows
	s     *Session
	side  *side
	ctx   context.Context
	leave func()
}

// enter begins a step. Close waits until leave.
func (s *Session) enter(ctx context.Context) (*call, error) {
	s.mu.Lock()
	if s.closed {
		lang := s.lang
		s.mu.Unlock()
		return nil, flows.Fail(lang, flows.ErrClosed)
	}
	// Under the lock, so Close cannot start waiting between the check and this.
	s.calls.Add(1)
	d := s.activeLocked()
	s.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(s.ctx, cancel)
	return &call{Flows: d.flows(), s: s, side: d, ctx: ctx, leave: func() {
		stop()
		cancel()
		s.calls.Done()
	}}, nil
}

// step runs one step between enter and leave.
func step[T any](ctx context.Context, s *Session, fn func(c *call) (T, error)) (T, error) {
	c, err := s.enter(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	defer c.leave()
	out, err := fn(c)
	if err != nil {
		if s.ctx.Err() != nil {
			// The step was cut short, and not by what it says.
			err = flows.ErrClosed
		}
		var zero T
		return zero, flows.Fail(c.Lang, err)
	}
	return out, nil
}

// done is the result of a step that has none.
type done struct{}

// act is step for one with no result.
func act(ctx context.Context, s *Session, fn func(c *call) error) error {
	_, err := step(ctx, s, func(c *call) (done, error) { return done{}, fn(c) })
	return err
}

// SetLanguage chooses a language by its tag, or follows the device for an empty
// one. Everything with a sentence in it is told again. A list of songs is read
// again by its screen.
func (s *Session) SetLanguage(tag string) error {
	lang := i18n.Lang(tag)
	if tag == "" {
		lang = i18n.Match(s.opts.Languages...)
	} else if !slices.Contains(i18n.Supported, lang) {
		return flows.Fail(s.language(), fmt.Errorf("unknown language %q", tag))
	}
	s.mu.Lock()
	s.lang = lang
	s.mu.Unlock()
	err := s.prefs.change(func(p *stored) { p.Language = i18n.Lang(tag) })
	s.TellAll()
	// The lists of the queue manager hold sentences as well.
	s.active().ask()
	if err != nil {
		return flows.Fail(lang, err)
	}
	return nil
}

// Words are the texts of the app in the session's language.
func (s *Session) Words() Words { return wordsIn(s.language()) }

// Preferences is what the person chose in the app.
func (s *Session) Preferences() Preferences {
	held := s.prefs.get()
	s.mu.Lock()
	defer s.mu.Unlock()
	return Preferences{Language: string(held.Language), Speaks: s.lang.Tag(), Languages: Languages(),
		Address: held.Address, ShowActions: s.showActions}
}

// ShowActions shows or hides the buttons that play a song next or at once. They
// are hidden at each start, so that nobody cuts ahead by a slip of a finger.
func (s *Session) ShowActions(on bool) {
	s.mu.Lock()
	s.showActions = on
	s.mu.Unlock()
	s.out.put(KindPreferences)
}
