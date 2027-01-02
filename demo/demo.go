// Package demo is a simulated karaoke machine, for trying the app without a
// real one. It keeps its queue and playback in memory and never touches the
// network.
package demo

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/protocol"
)

const (
	tick       = time.Second
	songLength = 3 * time.Minute
	lyricEvery = 6 * time.Second
	// maxShift is how far the key and the tempo go either way.
	maxShift = 6
)

// Machine is the simulated karaoke machine. It implements flows.Backend.
type Machine struct {
	songs map[string]catalog.Song
	name  string

	mu       sync.Mutex
	current  string
	paused   bool
	position time.Duration
	queue    []flows.QueueEntry
	key      int
	tempo    int
	volume   int
	mic      int
	echo     int

	onStatus func(*flows.Status)
	onQueue  func(*flows.Queue)
}

var _ flows.Backend = (*Machine)(nil)

// New returns a machine that is playing a song, with two more in the queue.
// name is shown beside the songs added from this app.
func New(name string) *Machine {
	m := &Machine{
		songs: map[string]catalog.Song{}, name: name,
		volume: protocol.VolumeNudge(50, 0),
		mic:    protocol.VolumeNudge(50, 0),
		echo:   protocol.VolumeNudge(30, 0),
	}
	list := Songs()
	for _, s := range list {
		m.songs[strconv.Itoa(s.ID)] = s
	}
	m.current = strconv.Itoa(list[0].ID)
	m.queue = []flows.QueueEntry{
		m.entry(strconv.Itoa(list[9].ID), "Ana"),
		m.entry(strconv.Itoa(list[24].ID), "Leo"),
	}
	return m
}

// Run plays until ctx ends.
func (m *Machine) Run(ctx context.Context) {
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.advance(tick)
		}
	}
}

// advance moves the playback on by d, and to the next song at the end of one.
func (m *Machine) advance(d time.Duration) {
	m.mu.Lock()
	if m.current == "" || m.paused {
		m.mu.Unlock()
		return
	}
	ended := false
	if m.position += d; m.position >= songLength {
		m.playNext()
		ended = true
	}
	m.unlockAndPublish(ended)
}

// playNext starts the first queued song, or stops when there is none. The
// caller holds the lock.
func (m *Machine) playNext() {
	m.current, m.position, m.paused = "", 0, false
	if len(m.queue) > 0 {
		m.current = m.queue[0].SongID
		m.queue = slices.Delete(m.queue, 0, 1)
	}
}

// unlockAndPublish releases the lock and reports the state, and the queue too
// when it changed. The callbacks run without the lock, because the screens read
// the state back from them.
func (m *Machine) unlockAndPublish(queue bool) {
	st, q := m.status(), m.queueNow()
	onStatus, onQueue := m.onStatus, m.onQueue
	m.mu.Unlock()
	if onStatus != nil {
		onStatus(st)
	}
	if queue && onQueue != nil {
		onQueue(q)
	}
}

// status is the state the screens show. The caller holds the lock.
func (m *Machine) status() *flows.Status {
	st := &flows.Status{
		Key: m.key, Tempo: m.tempo, Volume: m.volume, Mic: m.mic, Echo: m.echo,
	}
	if len(m.queue) > 0 {
		st.Next = m.songs[m.queue[0].SongID].Title
	}
	if song, ok := m.songs[m.current]; ok {
		st.Title, st.SongID, st.Position = song.Title, m.current, m.position
		lines := lyrics[song.LanType]
		at := int(m.position/lyricEvery) * 2 % len(lines)
		st.Lyrics = lines[at : at+2]
	}
	return st
}

// queueNow copies the queue. The caller holds the lock.
func (m *Machine) queueNow() *flows.Queue {
	return &flows.Queue{Total: len(m.queue), Entries: slices.Clone(m.queue)}
}

func (m *Machine) entry(songID, by string) flows.QueueEntry {
	return flows.QueueEntry{EntryID: songID, SongID: songID, By: by}
}

// Online is always true: there is nothing to lose the connection to.
func (m *Machine) Online() bool { return true }

// Addr is empty: the machine is not on the network.
func (m *Machine) Addr() string { return "" }

// LastError is always nil.
func (m *Machine) LastError() error { return nil }

// Status is the playback state.
func (m *Machine) Status() *flows.Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status()
}

// Queue is the list of songs waiting to play.
func (m *Machine) Queue() *flows.Queue {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.queueNow()
}

// RefreshQueue reports the queue again.
func (m *Machine) RefreshQueue(context.Context) error {
	m.mu.Lock()
	m.unlockAndPublish(true)
	return nil
}

// Control runs one transport or mixer action. As on the unit, the key and the
// tempo move by amount and the volumes are set to it.
func (m *Machine) Control(_ context.Context, action string, amount, _ int) error {
	m.mu.Lock()
	queue := false
	switch action {
	case "pause":
		if m.current == "" {
			m.playNext()
			queue = true
		} else {
			m.paused = !m.paused
		}
	case "stop":
		m.current, m.position, m.paused = "", 0, false
	case "next", "skip":
		m.playNext()
		queue = true
	case "repeat":
		m.position, m.paused = 0, false
	case "key":
		m.key = shift(m.key + amount)
	case "tempo":
		m.tempo = shift(m.tempo + amount)
	case "reset-key":
		m.key = 0
	case "reset-tempo":
		m.tempo = 0
	case "volume":
		m.volume = protocol.VolumeNudge(amount, 0)
	case "mic":
		m.mic = protocol.VolumeNudge(amount, 0)
	case "reverb":
		m.echo = protocol.VolumeNudge(amount, 0)
	case "melody":
		// The state does not show the melody, so there is nothing to change.
	default:
		m.mu.Unlock()
		return fmt.Errorf("unknown action %q", action)
	}
	m.unlockAndPublish(queue)
	return nil
}

func shift(n int) int { return max(-maxShift, min(maxShift, n)) }

// SongAction queues, plays or removes one song. The queue holds each song at
// most once, as the unit's does.
func (m *Machine) SongAction(_ context.Context, action, songID string) error {
	if _, ok := m.songs[songID]; !ok {
		return fmt.Errorf("unknown song %q", songID)
	}
	m.mu.Lock()
	at := slices.IndexFunc(m.queue, func(e flows.QueueEntry) bool { return e.SongID == songID })
	remove := func() {
		if at >= 0 {
			m.queue = slices.Delete(m.queue, at, at+1)
		}
	}
	switch action {
	case "reserve":
		if at < 0 {
			m.queue = append(m.queue, m.entry(songID, m.name))
		}
	case "reserve-top":
		remove()
		m.queue = slices.Insert(m.queue, 0, m.entry(songID, m.name))
	case "play":
		remove()
		m.current, m.position, m.paused = songID, 0, false
	case "remove":
		remove()
	default:
		m.mu.Unlock()
		return fmt.Errorf("unknown action %q", action)
	}
	if m.current == "" && action != "remove" {
		m.playNext()
	}
	m.unlockAndPublish(true)
	return nil
}

// EntryAction moves or removes one queued song. An entry that has left the
// queue in the meantime is not an error.
func (m *Machine) EntryAction(_ context.Context, action, entryID string) error {
	m.mu.Lock()
	at := slices.IndexFunc(m.queue, func(e flows.QueueEntry) bool { return e.EntryID == entryID })
	to := at
	switch action {
	case "up":
		to--
	case "down":
		to++
	case "remove":
	default:
		m.mu.Unlock()
		return fmt.Errorf("unknown action %q", action)
	}
	switch {
	case at < 0:
	case action == "remove":
		m.queue = slices.Delete(m.queue, at, at+1)
	case to >= 0 && to < len(m.queue):
		m.queue[at], m.queue[to] = m.queue[to], m.queue[at]
	}
	m.unlockAndPublish(true)
	return nil
}

// Capabilities are the unit's, marked as a demo.
func (m *Machine) Capabilities() flows.Capabilities {
	return flows.Capabilities{EntryIDs: true, Demo: true}
}

// OnStatus registers the callback for the playback state.
func (m *Machine) OnStatus(fn func(*flows.Status)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onStatus = fn
}

// OnQueue registers the callback for the queue.
func (m *Machine) OnQueue(fn func(*flows.Queue)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onQueue = fn
}

// OnConnection does nothing: the connection never changes.
func (m *Machine) OnConnection(func(online bool, reason error)) {}
