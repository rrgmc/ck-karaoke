package flows

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/protocol"
)

// ErrOffline reports that the device is not currently reachable.
var ErrOffline = errors.New("device is offline")

// Device keeps one long-lived session to the karaoke unit and reconnects when it
// drops.
//
// A single shared session, rather than dialling per request, is what makes live
// status possible at all: the device pushes state continuously and only to a
// connected client.
type Device struct {
	identity protocol.Identity
	logger   *slog.Logger
	onStatus func(*protocol.Status)
	// onConnection reports the session coming up or going down, so the UI can
	// say so rather than silently failing every button.
	onConnection func(online bool, reason error)
	// onQueue forwards reserved-list updates, which the device pushes as well as
	// sending on request.
	onQueue func(*protocol.Queue)
	// onAddress tells that the session moved to another address, which is no
	// change of the connection.
	onAddress func()

	mu sync.RWMutex
	// addr is where the device is dialled. A resolver may change it.
	addr string
	// resolve finds the device again after its address stopped answering.
	// searchFirst makes Run search before its first dial as well.
	resolve     Resolver
	searchFirst bool
	client      *client.Client
	err         error
	since       time.Time
	// lastFailure suppresses repeat notifications while reconnecting.
	lastFailure Reason
	// lastStatus is when the device last pushed state. It broadcasts roughly
	// every 1.5s unprompted, so silence is the most reliable sign the session
	// has died — more reliable than RakNet's own view, which stays "connected"
	// while the device quietly stops serving us.
	lastStatus time.Time
	// suspended stops Run from dialling. suspendC is closed to tell an open
	// session to end; resumeC is closed to release Run. Each is replaced by its
	// opposite transition, so a channel is only ever closed once.
	suspended bool
	suspendC  chan struct{}
	resumeC   chan struct{}
	// parkedC is closed once Run has closed the session after Suspend, or by
	// Resume. Nil while not suspended, and after it is closed.
	parkedC chan struct{}
	// searchNow makes Run search before its next dial; see Search.
	searchNow bool
}

// NewDevice returns a Device for addr, presenting the given client identity.
// Call Run to keep it connected.
func NewDevice(addr string, identity protocol.Identity, logger *slog.Logger, onStatus func(*protocol.Status)) *Device {
	// Without an address there is nothing to be offline yet, only something to
	// find.
	err := ErrOffline
	if addr == "" {
		err = ErrNoDevice
	}
	return &Device{
		addr:     addr,
		identity: identity,
		logger:   logger,
		onStatus: onStatus,
		err:      err,
		suspendC: make(chan struct{}),
	}
}

// Resolver searches the network for the device. current is the address in
// use, which a resolver should keep when the device still answers there. It
// returns the address to dial, or an error when no device answered.
type Resolver func(ctx context.Context, current string) (string, error)

// SetResolver makes Run search for the device whenever a dial fails, and
// switch to the address the search finds. The device gets its address by DHCP,
// so the one it was last seen at can go stale while the app is closed.
//
// With searchFirst, Run also searches before its first dial. That is for a
// session started on a remembered address: dialling an address nothing answers
// on takes up to DialTimeout to fail, while a search takes a few seconds.
//
// Call it before Run.
func (d *Device) SetResolver(fn Resolver, searchFirst bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.resolve, d.searchFirst = fn, searchFirst
}

// research runs the resolver, if there is one, and moves to the address it
// finds. A failed search keeps the current address: broadcasts can be dropped
// on networks where a direct dial still works.
func (d *Device) research(ctx context.Context) {
	d.mu.RLock()
	fn, current := d.resolve, d.addr
	d.mu.RUnlock()
	if fn == nil {
		return
	}
	addr, err := fn(ctx, current)
	if err != nil {
		d.logger.Debug("device search found nothing; keeping the address", "addr", current, "error", err)
		return
	}
	if addr == "" || addr == current {
		return
	}
	d.mu.Lock()
	d.addr = addr
	// What failed at the old address is news again at this one.
	d.lastFailure = ""
	moved := d.onAddress
	d.mu.Unlock()
	d.logger.Info("device found at a new address", "addr", addr, "was", current)
	if moved != nil {
		moved()
	}
}

// Suspend closes the session and stops reconnecting until Resume is called. It
// returns at once; WaitSuspended waits until the session is closed.
//
// This is for the phones, which stop an app soon after it leaves the screen. A
// session left open would hold one of the device's five client slots until the
// unit timed it out by itself. Nothing on a desktop needs this.
func (d *Device) Suspend() {
	d.mu.Lock()
	if d.suspended {
		d.mu.Unlock()
		return
	}
	d.suspended = true
	d.resumeC, d.parkedC = make(chan struct{}), make(chan struct{})
	close(d.suspendC) // watch is waiting on this
	d.mu.Unlock()
	d.logger.Info("suspending the device session")
}

// Resume starts reconnecting again after Suspend.
//
// Presenting the same identity again is safe because Suspend closed the session
// rather than abandoning it — the same reason the staleness path can reconnect.
func (d *Device) Resume() {
	d.mu.Lock()
	if !d.suspended {
		d.mu.Unlock()
		return
	}
	d.suspended = false
	d.suspendC = make(chan struct{})
	close(d.resumeC) // Run is waiting on this
	d.parkedLocked()
	d.mu.Unlock()
	d.logger.Info("resuming the device session")
}

// Suspended reports whether the session is deliberately closed.
func (d *Device) Suspended() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.suspended
}

// parkedLocked tells WaitSuspended that there is nothing left to wait for.
func (d *Device) parkedLocked() {
	if d.parkedC != nil {
		close(d.parkedC)
		d.parkedC = nil
	}
}

// WaitSuspended waits, after Suspend, until the session is closed and the
// device has been told. It needs Run to be running.
func (d *Device) WaitSuspended(ctx context.Context) error {
	d.mu.RLock()
	parkedC := d.parkedC
	d.mu.RUnlock()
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

// Search looks for the device now, and moves to the address the resolver
// gives. It closes an open session and cuts a dial or a wait short. It does
// nothing without a resolver, or while suspended: Run then searches after
// Resume.
func (d *Device) Search() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.resolve == nil {
		return
	}
	d.searchNow = true
	if !d.suspended {
		close(d.suspendC)
		d.suspendC = make(chan struct{})
	}
}

// takeSearch reports whether Search was called since the last time.
func (d *Device) takeSearch() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.searchNow
	d.searchNow = false
	return now
}

// waitResume blocks while suspended, reporting false if the context ended first.
func (d *Device) waitResume(ctx context.Context) bool {
	d.mu.Lock()
	suspended, resumeC := d.suspended, d.resumeC
	if suspended {
		// Run has closed the session by the time it waits here.
		d.parkedLocked()
	}
	d.mu.Unlock()
	if !suspended {
		return true
	}
	select {
	case <-ctx.Done():
		return false
	case <-resumeC:
		return true
	}
}

// OnStatus registers a callback for the state the device pushes, replacing
// the one given to NewDevice.
func (d *Device) OnStatus(fn func(*protocol.Status)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.onStatus = fn
}

// OnQueue registers a callback for reserved-list updates.
func (d *Device) OnQueue(fn func(*protocol.Queue)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.onQueue = fn
}

// LastQueue returns the most recent reserved list, or nil.
func (d *Device) LastQueue() *protocol.Queue {
	c, err := d.get()
	if err != nil {
		return nil
	}
	return c.LastQueue()
}

// OnConnection registers a callback for the session coming up or going down.
// It fires only on a change, not on every reconnect attempt, so a device that is
// off does not produce a notification every few seconds.
func (d *Device) OnConnection(fn func(online bool, reason error)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.onConnection = fn
}

// OnAddress registers a callback for the session moving to another address,
// which a search found or somebody typed. Addr gives the new one.
func (d *Device) OnAddress(fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.onAddress = fn
}

// Run maintains the session until ctx is cancelled. It returns only when the
// context ends.
func (d *Device) Run(ctx context.Context) {
	backoff := time.Second
	const maxBackoff = 30 * time.Second

	d.mu.RLock()
	search := d.searchFirst
	d.mu.RUnlock()

	for ctx.Err() == nil {
		// Suspended sessions stay closed. Checked before dialling rather than
		// after, so being suspended costs nothing at all.
		if !d.waitResume(ctx) {
			return
		}
		// Taken before the search, so that a Suspend or a Search during it cuts
		// what follows short.
		d.mu.RLock()
		suspendC := d.suspendC
		d.mu.RUnlock()
		if asked := d.takeSearch(); search || asked {
			searchCtx, cancelSearch := context.WithCancel(ctx)
			stopWatching := cancelOn(searchCtx, suspendC, cancelSearch)
			d.research(searchCtx)
			stopWatching()
			cancelSearch()
			if ctx.Err() != nil {
				return
			}
		}
		addr := d.Addr()

		// No address yet: the app has never found the device, and this search
		// did not either. Search again soon rather than on the slow ladder,
		// because on macOS and iOS the first searches fail until the user
		// answers the local network prompt.
		if addr == "" {
			d.reportDialFailure(ErrNoDevice)
			d.setDown(ErrNoDevice)
			if !sleep(ctx, noAddressPause, suspendC) {
				return
			}
			continue
		}

		// Bounded, because Run's context is the process lifetime and carries no
		// deadline of its own — and go-raknet only sets a socket deadline when
		// the context has one. Against an address that answers nothing at all,
		// rather than refusing, the MTU discovery read blocks forever: Run stops
		// in Dial and never comes back, so the session is dead while the
		// reconnect loop still looks healthy. A stale DHCP lease is enough to
		// reach that, which is the ordinary way this device moves.
		d.mu.RLock()
		identity := d.identity
		d.mu.RUnlock()
		dialCtx, cancelDial := context.WithTimeout(ctx, DialTimeout)
		stopWatching := cancelOn(dialCtx, suspendC, cancelDial)
		c, err := client.Dial(dialCtx, addr, client.Options{
			Identity: &identity,
			Logger:   d.logger,
		})
		cancelDial()
		stopWatching()
		if err != nil && interrupted(suspendC) {
			// Cut short by Suspend or Search, which says nothing about the
			// address.
			continue
		}
		// A failed dial may mean the device has moved; a session that came up
		// proves the address, so the next reconnect tries it first.
		search = err != nil
		if err != nil {
			d.reportDialFailure(err)
			d.setDown(err)
			d.logger.Warn("device unreachable, retrying", "addr", addr, "error", err, "in", backoff)
			// Suspending during the backoff has to take effect now, not up to
			// maxBackoff later: on iOS this runs while the app is being put away.
			if !sleep(ctx, backoff, suspendC) {
				return
			}
			backoff = min(backoff*2, maxBackoff)
			continue
		}

		backoff = time.Second
		c.OnStatus(d.trackStatus)
		c.OnQueue(d.forwardQueue)
		d.setUp(c)
		d.logger.Info("device connected", "addr", c.RemoteAddr(),
			"serverGUID", fmt.Sprintf("%#016x", c.ServerGUID()))

		d.watch(ctx, c, suspendC)
	}
}

// ErrNoDevice reports that no device has been found yet, so there is no
// address to dial.
var ErrNoDevice = errors.New("no karaoke device found yet")

// noAddressPause is the wait between searches while no device has been found.
var noAddressPause = 3 * time.Second

// StaleAfter is how long the device may go silent before the session is treated
// as dead. It pushes state about every 1.5s, so this is a wide margin.
const StaleAfter = 15 * time.Second

// DialTimeout bounds one connection attempt. RakNet's opening exchange sends
// twelve packets over about six seconds — four tries at each of three MTU sizes
// — before it even starts asking for the connection, so this has to be well
// clear of that; a timeout only means the ladder in Run backs off and tries
// again, which is what should happen to an address nothing is answering on.
const DialTimeout = 30 * time.Second

// trackStatus records that the device is still talking to us, then passes the
// update on.
func (d *Device) trackStatus(st *protocol.Status) {
	d.mu.Lock()
	d.lastStatus = time.Now()
	fn := d.onStatus
	d.mu.Unlock()
	if fn != nil {
		fn(st)
	}
}

func (d *Device) forwardQueue(q *protocol.Queue) {
	d.mu.RLock()
	fn := d.onQueue
	d.mu.RUnlock()
	if fn != nil {
		fn(q)
	}
}

// watch blocks until the session ends, either because raknet noticed or because
// the device went quiet.
//
// The second case is the one that matters. These units serve a single client, so
// a remote that connects elsewhere takes the slot and ours is silently dropped —
// RakNet keeps thinking it is connected and every command then times out
// forever. Watching for silence is what turns that into a reconnect.
func (d *Device) watch(ctx context.Context, c *client.Client, suspendC <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.Close()
			return

		case <-suspendC:
			// Closed rather than abandoned: an abandoned session holds one of the
			// device's client slots until the unit times it out.
			d.setDown(ErrOffline)
			c.Close()
			return

		case <-c.Context().Done():
			d.setDown(ErrOffline)
			d.logger.Warn("device session ended, reconnecting")
			c.Close()
			return

		case <-ticker.C:
			d.mu.RLock()
			last := d.lastStatus
			d.mu.RUnlock()
			if time.Since(last) > StaleAfter {
				d.logger.Warn("device stopped sending status, dropping the session",
					"silent_for", time.Since(last).Round(time.Second))
				d.setDown(ErrOffline)
				c.Close()
				return
			}
		}
	}
}

func (d *Device) setUp(c *client.Client) {
	d.mu.Lock()
	was := d.client != nil
	d.client, d.err, d.since, d.lastFailure = c, nil, time.Now(), ""
	d.lastStatus = time.Now()
	fn := d.onConnection
	d.mu.Unlock()
	if fn != nil && !was {
		fn(true, nil)
	}
}

func (d *Device) setDown(err error) {
	d.mu.Lock()
	was := d.client != nil
	d.client, d.err = nil, err
	fn := d.onConnection
	d.mu.Unlock()
	if fn != nil && was {
		fn(false, err)
	}
}

// reportDialFailure announces a failed connection attempt once per distinct
// reason, so a device that is off does not produce a notification every few
// seconds while the backoff grinds on.
func (d *Device) reportDialFailure(err error) {
	d.mu.Lock()
	// Not the error's own text, which may name another local port each time.
	reason := ReasonOf(err)
	same := d.lastFailure == reason
	d.lastFailure = reason
	fn := d.onConnection
	d.mu.Unlock()
	if fn != nil && !same {
		fn(false, err)
	}
}

// LastError returns why the device is unavailable, or nil when it is connected.
func (d *Device) LastError() error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.err
}

// Online reports whether commands can be sent right now.
func (d *Device) Online() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.client != nil
}

// Addr returns the device address in use.
func (d *Device) Addr() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.addr
}

// Identity returns the client identity this device session presents.
func (d *Device) Identity() protocol.Identity {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.identity
}

// SetName changes the name the device shows beside songs queued from this
// session. The device reads it when the session opens, so an open session is
// closed and Run opens a new one under the new name.
func (d *Device) SetName(name string) {
	d.mu.Lock()
	if d.identity.Name == name {
		d.mu.Unlock()
		return
	}
	d.identity.Name = name
	c := d.client
	d.mu.Unlock()
	d.logger.Info("session name changed; reconnecting", "name", name)
	if c != nil {
		// On its own goroutine: Close waits for the disconnect to go out, and
		// the caller is a request someone is waiting on.
		go c.Close()
	}
}

// Status returns the last state the device pushed, or nil.
func (d *Device) Status() *protocol.Status {
	c, err := d.get()
	if err != nil {
		return nil
	}
	return c.Status()
}

func (d *Device) get() (*client.Client, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.client == nil {
		// Only wrapped when there is something to add. The stored reason is often
		// ErrOffline itself, and wrapping that in itself read "device is offline:
		// device is offline" in the UI.
		if d.err != nil && !errors.Is(d.err, ErrOffline) {
			return nil, fmt.Errorf("%w: %v", ErrOffline, d.err)
		}
		return nil, ErrOffline
	}
	return d.client, nil
}

// Do runs fn against the live session, or fails fast if the device is offline.
// Every handler goes through here so there is one place that knows about the
// disconnected case.
func (d *Device) Do(fn func(*client.Client) error) error {
	c, err := d.get()
	if err != nil {
		return err
	}
	return fn(c)
}

// cancelOn calls cancel when interrupt closes, until ctx ends or the function
// it returns is called.
func cancelOn(ctx context.Context, interrupt <-chan struct{}, cancel func()) (stop func()) {
	done := make(chan struct{})
	go func() {
		select {
		case <-interrupt:
			cancel()
		case <-ctx.Done():
		case <-done:
		}
	}()
	return sync.OnceFunc(func() { close(done) })
}

func interrupted(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}

// sleep waits, reporting false only if the context ended — a suspend cuts the
// wait short but the loop carries on, to block on Resume instead.
func sleep(ctx context.Context, d time.Duration, interrupt <-chan struct{}) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-interrupt:
		return true
	case <-t.C:
		return true
	}
}
