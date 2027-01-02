package flows

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/protocol"
)

// Unit is the karaoke unit as a Backend, over a RakNet session.
type Unit struct{ dev *Device }

// NewUnit drives the steps from a RakNet session to the unit.
func NewUnit(dev *Device) Unit { return Unit{dev} }

// Device is the session behind the unit.
func (u Unit) Device() *Device { return u.dev }

// DeviceOf returns the RakNet session behind a backend, or nil when the
// backend is not the unit.
func DeviceOf(b Backend) *Device {
	if u, ok := b.(interface{ Device() *Device }); ok {
		return u.Device()
	}
	return nil
}

func (u Unit) Online() bool     { return u.dev.Online() }
func (u Unit) Addr() string     { return u.dev.Addr() }
func (u Unit) LastError() error { return u.dev.LastError() }

func (u Unit) Status() *Status { return unitStatus(u.dev.Status()) }
func (u Unit) Queue() *Queue   { return unitQueue(u.dev.LastQueue()) }

func (u Unit) RefreshQueue(ctx context.Context) error {
	return u.dev.Do(func(c *client.Client) error {
		_, err := c.Queue(ctx, 0, 50)
		return err
	})
}

func (u Unit) Control(ctx context.Context, action string, amount, mic int) error {
	return unitAck(u.dev.Do(func(c *client.Client) error {
		switch action {
		case "pause":
			return c.Pause(ctx)
		case "stop":
			return c.Stop(ctx)
		case "next":
			return c.NextSong(ctx)
		case "skip":
			return c.Skip(ctx)
		case "repeat":
			return c.Repeat(ctx)
		case "key":
			return c.SetKey(ctx, amount)
		case "tempo":
			return c.SetTempo(ctx, amount)
		case "reset-key":
			return c.ResetKey(ctx)
		case "reset-tempo":
			return c.ResetTempo(ctx)
		case "volume":
			return c.SetVolume(ctx, amount)
		case "mic":
			return c.SetMicVolume(ctx, mic, amount)
		case "reverb":
			return c.SetReverb(ctx, amount)
		case "melody":
			return c.SetMelody(ctx)
		default:
			return fmt.Errorf("unknown action %q", action)
		}
	}))
}

func (u Unit) SongAction(ctx context.Context, action, songID string) error {
	return unitAck(u.dev.Do(func(c *client.Client) error {
		switch action {
		case "reserve":
			return c.Reserve(ctx, songID)
		case "reserve-top":
			return c.ReserveFirst(ctx, songID)
		case "play":
			return c.PlayNow(ctx, songID)
		case "remove":
			return c.RemoveFromQueue(ctx, songID)
		default:
			return fmt.Errorf("unknown action %q", action)
		}
	}))
}

// EntryAction moves or removes a queued song. The unit's queue has no entry
// ids, but it holds each song at most once, so the song id serves as one.
func (u Unit) EntryAction(ctx context.Context, action, songID string) error {
	err := u.dev.Do(func(c *client.Client) error {
		switch action {
		case "up":
			return c.MoveInQueue(ctx, songID, -1)
		case "down":
			return c.MoveInQueue(ctx, songID, 1)
		case "remove":
			return c.RemoveFromQueue(ctx, songID)
		default:
			return fmt.Errorf("unknown action %q", action)
		}
	})
	if action == "remove" {
		return unitAck(err)
	}
	// A move waits for the queue between commands, so a deadline means it
	// stopped partway, not that an echo went missing.
	return err
}

// Capabilities are the unit's: queued songs are moved and removed by song id.
func (u Unit) Capabilities() Capabilities { return Capabilities{EntryIDs: true} }

func (u Unit) OnStatus(fn func(*Status)) {
	u.dev.OnStatus(func(st *protocol.Status) { fn(unitStatus(st)) })
}

func (u Unit) OnQueue(fn func(*Queue)) {
	u.dev.OnQueue(func(q *protocol.Queue) { fn(unitQueue(q)) })
}

func (u Unit) OnConnection(fn func(online bool, reason error)) {
	u.dev.OnConnection(fn)
}

// unitAck turns a missing echo into ErrNotAcknowledged.
//
// The unit acknowledges most commands but not always, and it ignores key and
// tempo outright when nothing is playing. The command was still sent, so only
// a broken connection is a failure.
func unitAck(err error) error {
	if err == nil {
		return nil
	}
	// The time limit of a step is shorter than the client's own echo timer, so in
	// practice the deadline is what fires; match it directly rather than relying
	// on the wording that carries it.
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "timed out waiting for echo") {
		return fmt.Errorf("%w: %v", ErrNotAcknowledged, err)
	}
	return err
}

func unitStatus(st *protocol.Status) *Status {
	if st == nil {
		return nil
	}
	return &Status{
		Title:    st.CurrentSong,
		SongID:   st.CurrentSongID,
		Next:     st.NextSong,
		Position: st.SongPosition,
		Key:      st.Key,
		Tempo:    st.Tempo,
		Volume:   st.MusicVolume,
		Mic:      st.MicVolume,
		Echo:     st.Echo,
		Lyrics:   st.Lyrics,
	}
}

func unitQueue(q *protocol.Queue) *Queue {
	if q == nil {
		return nil
	}
	out := &Queue{Total: q.Total, Start: q.Start, Entries: make([]QueueEntry, len(q.Entries))}
	for i, e := range q.Entries {
		out.Entries[i] = QueueEntry{EntryID: e.SongID, SongID: e.SongID, By: e.QueuedBy()}
	}
	return out
}
