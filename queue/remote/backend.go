// Package remote drives CK Karaoke's steps from a CK Queue Manager, through
// its KaraokeMachine API. It is the backend of the CK Queue Remote build,
// which never opens a session with the karaoke unit itself.
package remote

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/queue/kmapi/wire"
	"github.com/rrgmc/ck-karaoke/queue/kmclient"
)

// Backend is a flows.Backend over a queue manager's API. Call Run to keep the
// event stream open.
type Backend struct {
	client *kmclient.Client
	log    *slog.Logger

	mu           sync.Mutex
	id, name     string // the queue manager's, once known
	tokenFile    string
	singerFile   string
	level        wire.Level // this app's, when last asked
	streaming    bool
	state        *wire.State
	queue        *wire.Queue
	err          error // why it is not online; nil when online
	onStatus     func(*flows.Status)
	onQueue      func(*flows.Queue)
	onConnection func(bool, error)
	// resolve finds the queue manager again; see SetResolver. onReached
	// runs each time the event stream opens; see OnReached.
	resolve   Resolver
	onReached func()
	// hooks counts OnReached calls under way, which Run waits for.
	hooks sync.WaitGroup

	// suspended stops Run from asking. cut ends what Run does now, resumeC is
	// closed to release it, and parkedC once it has stopped; see Suspend.
	suspended bool
	cut       context.CancelFunc
	resumeC   chan struct{}
	parkedC   chan struct{}

	// files is held while tokenFile or singerFile is read or written. Windows
	// refuses to replace a file that somebody reads.
	files sync.Mutex
	// singers is what singerFile holds, once it was read; files guards it.
	singers *singerFile
}

// Resolver searches for the queue manager. current is the base address in
// use, empty when none is known, and a resolver keeps it while the queue
// manager still answers there. It returns the base address to use, or an
// error when nothing answered.
type Resolver func(ctx context.Context, current string) (string, error)

// SetResolver makes Run search for the queue manager before each attempt to
// open the event stream, and move to the address the search finds. Call it
// before Run.
func (b *Backend) SetResolver(fn Resolver) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.resolve = fn
}

// OnReached registers fn to run, on its own goroutine, each time the event
// stream to the queue manager opens. Run waits for it before returning. It is how the song list is checked
// against the queue manager's without holding up the start. Call it before
// Run.
func (b *Backend) OnReached(fn func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onReached = fn
}

// noAddressPause is the wait between searches while no queue manager has
// been found.
var noAddressPause = 3 * time.Second

// research runs the resolver, if there is one, and moves to the address it
// finds. A failed search keeps the current address.
func (b *Backend) research(ctx context.Context) {
	b.mu.Lock()
	fn := b.resolve
	b.mu.Unlock()
	if fn == nil {
		return
	}
	current := b.client.Base()
	base, err := fn(ctx, current)
	if err != nil {
		b.log.Debug("queue manager search found nothing; keeping the address", "addr", current, "error", err)
		return
	}
	if base == "" || base == current {
		return
	}
	b.forget()
	b.client.SetBase(base)
	b.log.Info("queue manager found at a new address", "addr", base, "was", current)
}

// forget drops what belongs to the queue manager in use, before a move to
// another address: there may be another one there. The token and the seat come
// back from their files by its id.
func (b *Backend) forget() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokenFile != "" {
		b.client.SetToken("")
	}
	b.id, b.name, b.level = "", "", wire.LevelView
	b.state, b.queue = nil, nil
}

// Suspend stops asking the queue manager until Resume is called, for an app
// that leaves the screen. It returns at once; WaitSuspended waits until Run has
// stopped.
func (b *Backend) Suspend() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.suspended {
		return
	}
	b.suspended = true
	b.resumeC, b.parkedC = make(chan struct{}), make(chan struct{})
	if b.cut != nil {
		b.cut()
	}
}

// Resume asks again after Suspend.
func (b *Backend) Resume() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.suspended {
		return
	}
	b.suspended = false
	close(b.resumeC)
	b.parkedLocked()
}

// WaitSuspended waits, after Suspend, until nothing more is asked. It needs Run
// to be running.
func (b *Backend) WaitSuspended(ctx context.Context) error {
	b.mu.Lock()
	parkedC := b.parkedC
	b.mu.Unlock()
	if parkedC == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-parkedC:
		return nil
	}
}

func (b *Backend) parkedLocked() {
	if b.parkedC != nil {
		close(b.parkedC)
		b.parkedC = nil
	}
}

// Search looks for the queue manager now, and moves to the address the
// resolver gives.
func (b *Backend) Search() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cut != nil {
		b.cut()
	}
}

// begin waits while suspended. It then returns the context of one round of Run,
// which Suspend and Search end, or false when ctx has ended.
func (b *Backend) begin(ctx context.Context) (context.Context, bool) {
	for {
		b.mu.Lock()
		if !b.suspended {
			round, cut := context.WithCancel(ctx)
			b.cut = cut
			b.mu.Unlock()
			return round, ctx.Err() == nil
		}
		resumeC := b.resumeC
		b.parkedLocked()
		b.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, false
		case <-resumeC:
		}
	}
}

var _ flows.Backend = (*Backend)(nil)

// New returns a backend for the queue manager c talks to.
func New(c *kmclient.Client, logger *slog.Logger) *Backend {
	if logger == nil {
		logger = slog.Default()
	}
	return &Backend{client: c, log: logger, err: downReason(c)}
}

// downReason is why there is no event stream: without an address there is
// nothing to reach yet, only something to find.
func downReason(c *kmclient.Client) error {
	if c.Base() == "" {
		return flows.ErrNoQueueManager
	}
	return flows.ErrQueueManager
}

// Client is the API client the backend uses.
func (b *Backend) Client() *kmclient.Client { return b.client }

// Run follows the event stream until ctx ends, reconnecting with a backoff.
func (b *Backend) Run(ctx context.Context) {
	// Returning with a hook still running would let the caller close what the
	// hook is using.
	defer b.hooks.Wait()
	for {
		round, ok := b.begin(ctx)
		if !ok {
			return
		}
		b.follow(round)
		if ctx.Err() != nil {
			return
		}
		// Cut short by Suspend or Search.
		b.setStream(false, nil)
	}
}

// follow is Run until ctx ends.
func (b *Backend) follow(ctx context.Context) {
	backoff := time.Second
	const maxBackoff = 30 * time.Second
	for ctx.Err() == nil {
		b.research(ctx)
		if ctx.Err() != nil {
			return
		}
		if b.client.Base() == "" {
			// Nothing found yet, so nothing to connect to. Search again
			// soon: on macOS and iOS the first searches fail until the user
			// answers the local network prompt.
			b.setStream(false, kmclient.ErrNoServer)
			select {
			case <-ctx.Done():
				return
			case <-time.After(noAddressPause):
			}
			continue
		}
		b.identify(ctx)
		b.refreshLevel(ctx)
		// The queue is read once per connection: the stream only carries it
		// when it changes.
		if q, err := b.client.Queue(ctx); err == nil {
			b.setQueue(&q)
		}
		reached := false
		err := b.client.Follow(ctx, func(e kmclient.Event) {
			backoff = time.Second
			if !reached {
				reached = true
				b.mu.Lock()
				fn := b.onReached
				b.mu.Unlock()
				if fn != nil {
					b.hooks.Add(1)
					go func() {
						defer b.hooks.Done()
						fn()
					}()
				}
			}
			b.handle(ctx, e)
		})
		if ctx.Err() != nil {
			return
		}
		b.setStream(false, err)
		b.log.Warn("queue manager stream ended, retrying", "addr", b.client.Base(), "error", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (b *Backend) handle(ctx context.Context, e kmclient.Event) {
	switch e.Kind {
	case "state":
		if e.State != nil {
			b.setState(e.State)
		}
	case "queue_changed":
		if e.Queue != nil {
			b.setQueue(e.Queue)
		}
	case "desync":
		if q, err := b.client.Queue(ctx); err == nil {
			b.setQueue(&q)
		}
	}
}

func (b *Backend) setState(st *wire.State) {
	b.mu.Lock()
	b.streaming, b.state = true, st
	changed, online, reason := b.updateErrLocked()
	onStatus, onConnection := b.onStatus, b.onConnection
	status := b.statusLocked()
	b.mu.Unlock()
	if changed && onConnection != nil {
		onConnection(online, reason)
	}
	if onStatus != nil {
		onStatus(status)
	}
}

func (b *Backend) setQueue(q *wire.Queue) {
	b.mu.Lock()
	b.queue = q
	fn := b.onQueue
	out := queueOf(q)
	b.mu.Unlock()
	if fn != nil {
		fn(out)
	}
}

func (b *Backend) setStream(up bool, cause error) {
	b.mu.Lock()
	b.streaming = up
	if !up && cause != nil {
		b.log.Debug("queue manager stream down", "error", cause)
	}
	changed, online, reason := b.updateErrLocked()
	fn := b.onConnection
	b.mu.Unlock()
	if changed && fn != nil {
		fn(online, reason)
	}
}

// updateErrLocked recomputes why the backend is not online and reports
// whether that changed.
func (b *Backend) updateErrLocked() (changed, online bool, reason error) {
	var err error
	switch {
	case !b.streaming:
		err = downReason(b.client)
	case b.state != nil && !b.state.PlayerOnline:
		err = flows.ErrAway
	}
	// Both are nil or one of the sentinels, so identity is the comparison.
	changed = err != b.err
	b.err = err
	return changed, err == nil, err
}

// Online reports whether the queue manager answers and has the unit.
func (b *Backend) Online() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err == nil
}

// Addr is the queue manager's address.
func (b *Backend) Addr() string { return b.client.Base() }

// LastError is flows.ErrNoQueueManager, flows.ErrQueueManager, flows.ErrAway
// or nil.
func (b *Backend) LastError() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err
}

// Status is the last state the queue manager sent.
func (b *Backend) Status() *flows.Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.statusLocked()
}

func (b *Backend) statusLocked() *flows.Status {
	if b.state == nil {
		return nil
	}
	st := &flows.Status{Position: time.Duration(b.state.PositionMS) * time.Millisecond}
	if np := b.state.NowPlaying; np != nil {
		st.Title = np.Title
		if np.Origin.Number != nil {
			st.SongID = strconv.FormatUint(uint64(*np.Origin.Number), 10)
		}
	}
	if b.queue != nil && len(b.queue.Entries) > 0 {
		st.Next = b.queue.Entries[0].Title
	}
	return st
}

// Queue is the last queue the queue manager sent.
func (b *Backend) Queue() *flows.Queue {
	b.mu.Lock()
	defer b.mu.Unlock()
	return queueOf(b.queue)
}

func queueOf(q *wire.Queue) *flows.Queue {
	if q == nil {
		return nil
	}
	out := &flows.Queue{Total: q.Len, Entries: make([]flows.QueueEntry, len(q.Entries))}
	for i, e := range q.Entries {
		out.Entries[i] = flows.QueueEntry{
			EntryID: strconv.FormatUint(e.ID, 10),
			SongID:  strconv.FormatUint(uint64(e.Number), 10),
		}
		if e.Singer != nil {
			out.Entries[i].By = *e.Singer
		}
	}
	return out
}

// RefreshQueue reads the queue and publishes it.
func (b *Backend) RefreshQueue(ctx context.Context) error {
	q, err := b.client.Queue(ctx)
	if err != nil {
		return wrap(err)
	}
	b.setQueue(&q)
	return nil
}

// Control runs a transport action. The mixer, key and tempo are the unit's
// own and are not offered here.
func (b *Backend) Control(ctx context.Context, action string, _, _ int) error {
	var verb string
	switch action {
	case "pause":
		// The unit's button toggles; the API has a verb for each way.
		verb = "pause"
		b.mu.Lock()
		if b.state != nil && b.state.Transport != "playing" {
			verb = "play"
		}
		b.mu.Unlock()
	case "stop":
		verb = "stop"
	case "next", "skip":
		verb = "skip"
	case "repeat":
		verb = "restart"
	default:
		return fmt.Errorf("%w: %s", flows.ErrUnsupported, action)
	}
	st, err := b.client.Transport(ctx, verb)
	if err != nil {
		return wrap(err)
	}
	b.setState(&st)
	return nil
}

// SongAction queues a song, or removes it from the queue.
func (b *Backend) SongAction(ctx context.Context, action, songID string) error {
	song, err := strconv.Atoi(songID)
	if err != nil {
		return fmt.Errorf("bad song id %q", songID)
	}
	switch action {
	case "request":
		return b.request(ctx, song)
	case "reserve":
		_, err = b.client.AddToQueue(ctx, song)
	case "remove":
		entry, ok := b.entryOf(song)
		if !ok {
			return fmt.Errorf("song %d is not in the queue", song)
		}
		var q wire.Queue
		if q, err = b.client.RemoveEntry(ctx, entry); err == nil {
			b.setQueue(&q)
		}
	default:
		return fmt.Errorf("%w: %s", flows.ErrUnsupported, action)
	}
	return wrap(err)
}

// Capabilities: songs are requested for this phone's singer, entries have
// ids, and the unit's mixer and cutting ahead are not offered.
func (b *Backend) Capabilities() flows.Capabilities {
	return flows.Capabilities{Requests: true, EntryIDs: true, NoMixer: true, NoCutAhead: true}
}

// EntryAction moves an entry one place up or down, or removes it.
func (b *Backend) EntryAction(ctx context.Context, action, entryID string) error {
	entry, err := strconv.ParseUint(entryID, 10, 64)
	if err != nil {
		return fmt.Errorf("bad entry id %q", entryID)
	}
	var q wire.Queue
	switch action {
	case "remove":
		q, err = b.client.RemoveEntry(ctx, entry)
	case "up", "down":
		at, ok := b.indexOf(entry)
		if !ok {
			return fmt.Errorf("entry %d is not in the queue", entry)
		}
		if action == "up" {
			at--
		} else {
			at++
		}
		q, err = b.client.MoveEntry(ctx, entry, max(at, 0))
	default:
		return fmt.Errorf("%w: %s", flows.ErrUnsupported, action)
	}
	if err != nil {
		return wrap(err)
	}
	b.setQueue(&q)
	return nil
}

// indexOf finds an entry's 0-based place in the last queue.
func (b *Backend) indexOf(entry uint64) (int, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.queue == nil {
		return 0, false
	}
	for i, e := range b.queue.Entries {
		if e.ID == entry {
			return i, true
		}
	}
	return 0, false
}

// entryOf finds the first queue entry for a song.
func (b *Backend) entryOf(song int) (uint64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.queue == nil {
		return 0, false
	}
	for _, e := range b.queue.Entries {
		if int(e.Number) == song {
			return e.ID, true
		}
	}
	return 0, false
}

// OnStatus registers the status callback.
func (b *Backend) OnStatus(fn func(*flows.Status)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onStatus = fn
}

// OnQueue registers the queue callback.
func (b *Backend) OnQueue(fn func(*flows.Queue)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onQueue = fn
}

// OnConnection registers the connection callback.
func (b *Backend) OnConnection(fn func(online bool, reason error)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onConnection = fn
}

// wrap turns the API's errors into the ones package flows words.
func wrap(err error) error {
	var e *kmclient.Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, kmclient.ErrUnauthorized):
		return fmt.Errorf("%w: %v", flows.ErrNeedsCode, err)
	case errors.As(err, &e) && e.Code == "player_offline":
		return fmt.Errorf("%w: %v", flows.ErrAway, err)
	case errors.As(err, &e) && e.Code == "name_required":
		return fmt.Errorf("%w: %v", flows.ErrNameRequired, err)
	case errors.As(err, &e) && e.Code == "requests_closed":
		return fmt.Errorf("%w: %v", flows.ErrRequestsClosed, err)
	case errors.As(err, &e):
		return err
	default:
		return fmt.Errorf("%w: %v", flows.ErrQueueManager, err)
	}
}
