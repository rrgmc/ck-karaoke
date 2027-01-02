package session

import (
	"context"
	"sync"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// side is one machine with everything around it: the real one, or the demo's.
type side struct {
	s     *Session
	app   *App
	songs flows.SongList
	queue flows.Refresher

	// asks has a token while the queue manager should be asked; see ask.
	asks chan struct{}
	stop context.CancelFunc
	work sync.WaitGroup
	// pressing is held during a press on the player: one may count from the
	// state that the one before leaves.
	pressing sync.Mutex

	mu    sync.Mutex
	place *storedPlace
	held  lists
}

// lists are what the queue manager answered last. Nil is a list that this app
// does not have.
type lists struct {
	mine    *flows.MySongs
	evening *flows.Evening
	access  *flows.Access
}

// newSide puts the session over an app. Nothing runs before start.
func (s *Session) newSide(app *App) *side {
	d := &side{s: s, app: app, asks: make(chan struct{}, 1)}
	d.songs.Path, d.songs.Fetcher, d.songs.Logger = app.SongDB, app.Fetch, s.logger
	d.songs.From = app.Backend.Addr
	d.songs.Changed = func() {
		d.mark(KindSongList)
		if d.songs.Load() != nil {
			// The titles come from the song list.
			d.mark(KindNow, KindQueue)
			d.ask()
		}
	}
	if app.Songs != nil {
		d.songs.Store(app.Songs)
	}
	app.Backend.OnStatus(func(*flows.Status) { d.mark(KindNow) })
	app.Backend.OnQueue(func(*flows.Queue) {
		d.mark(KindQueue)
		d.ask()
	})
	app.Backend.OnConnection(d.connectionChanged)
	if dev := flows.DeviceOf(app.Backend); dev != nil {
		dev.OnAddress(func() { d.mark(KindConnection) })
	}
	return d
}

// Has and Fetch make a side the SongHolder of App.Run.
func (d *side) Has() bool { return d.songs.Load() != nil }
func (d *side) Fetch()    { d.songs.Fetch() }

func (d *side) start() {
	ctx, cancel := context.WithCancel(d.s.ctx)
	d.stop = cancel
	d.work.Go(func() { d.app.Run(ctx, d) })
	d.work.Go(func() { d.answer(ctx) })
	d.ask()
}

// close waits until the machine has been told that the app is gone, and closes
// the files.
func (d *side) close() error {
	d.stop()
	d.work.Wait()
	d.songs.Close()
	return d.app.Close()
}

// flows is the steps over this machine.
func (d *side) flows() flows.Flows {
	return flows.Flows{
		Backend: d.app.Backend, Songs: d.songs.Load(), Favorites: d.app.Favorites,
		AllowFolderDelete: d.s.opts.AllowFolderDelete, NameFile: d.app.NameFile,
		AppName: d.app.Title, Updates: d.app.Updates, Lang: d.s.language(), Logger: d.s.logger,
	}
}

// mark tells the screen that kinds changed, while this machine is the one on
// the screen.
func (d *side) mark(kinds ...Kind) {
	if d.s.active() == d {
		d.s.out.put(kinds...)
	}
}

func (d *side) connectionChanged(online bool, reason error) {
	d.mark(KindConnection, KindNow, KindQueue)
	d.ask()
	if online {
		if flows.DeviceOf(d.app.Backend) != nil {
			// The queue manager's song list is for App.Run.
			d.songs.Fetch()
		}
		d.refreshQueue()
	}

	s := d.s
	s.mu.Lock()
	quiet := s.paused || s.returning && online
	if online {
		s.returning = false
	}
	s.mu.Unlock()
	if !quiet && s.active() == d {
		s.notify(func(lang i18n.Lang) (flows.Said, bool) {
			return flows.ConnectionNotice(lang, online, reason)
		})
	}
}

// refreshQueue asks the machine for its queue. The answer comes to OnQueue.
func (d *side) refreshQueue() { d.queue.Refresh(d.app.Backend, d.s.logger) }

// ask has the queue manager asked for this phone's songs, the evening and the
// access level, and returns at once. Several calls in a row ask once.
func (d *side) ask() {
	select {
	case d.asks <- struct{}{}:
	default:
	}
}

// answer does what ask asked for, until ctx ends.
func (d *side) answer(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.asks:
		}
		f := d.flows()
		if f.HasSetup() {
			// First, because the level decides which lists there are.
			if a, err := f.Access(ctx); err == nil && ctx.Err() == nil {
				d.hold(func(l *lists) { l.access = &a })
				d.mark(KindAccess)
			}
		}
		if f.HasSinger() {
			if v, err := f.MySongs(ctx); err == nil && ctx.Err() == nil {
				d.hold(func(l *lists) {
					// A manager that is away for a moment empties no list.
					if v.Problem != nil && l.mine != nil {
						v.Name, v.Accepting, v.Requests = l.mine.Name, l.mine.Accepting, l.mine.Requests
					}
					l.mine = &v
				})
				d.mark(KindMySongs)
			}
		}
		if !f.HasHost() {
			d.hold(func(l *lists) { l.evening = nil })
		} else if v, err := f.Evening(ctx); err == nil && ctx.Err() == nil {
			d.hold(func(l *lists) {
				if v.Problem != nil && l.evening != nil {
					v.Accepting, v.Waiting, v.Singers = l.evening.Accepting, l.evening.Waiting, l.evening.Singers
				}
				l.evening = &v
			})
			d.mark(KindEvening)
		}
		d.mark(KindApp)
	}
}

func (d *side) hold(edit func(*lists)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	edit(&d.held)
}

func (d *side) lists() lists {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.held
}
