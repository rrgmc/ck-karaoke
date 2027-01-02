package flows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rrgmc/ck-karaoke/protocol"
)

// MaxShift is how far the key and the tempo go either way.
const MaxShift = 6

// settle is how long the machine gets to report its new state after a command.
const settle = 150 * time.Millisecond

// Now is what the Now screen shows.
type Now struct {
	Online bool `json:"online"`
	// HasSong is false while nothing plays; Next may still name a song.
	HasSong bool   `json:"has_song"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	SongID  string `json:"song_id"`
	// Position is how far into the song it is, as "1:05", and Seconds the same
	// as a number.
	Position string `json:"position"`
	Seconds  int    `json:"seconds"`
	Next     string `json:"next"`
	Key      int    `json:"key"`
	Tempo    int    `json:"tempo"`
	// The volumes are below zero while the machine has not told them.
	Volume int          `json:"volume"`
	Mic    int          `json:"mic"`
	Echo   int          `json:"echo"`
	Lyrics []string     `json:"lyrics"`
	Caps   Capabilities `json:"caps"`
	// FavID is SongID as a number, for the favorites star; zero when the song
	// has no usable id, and then the star is left out.
	FavID int `json:"favorite_id"`
	// Fav reports whether the song is filed in any favorites folder.
	Fav bool `json:"favorite"`
}

// Now describes what plays now.
func (f Flows) Now(ctx context.Context) Now { return f.DescribeNow(ctx, f.Backend.Status()) }

// DescribeNow words a playback state. st may be nil.
func (f Flows) DescribeNow(ctx context.Context, st *Status) Now {
	n := Now{Online: f.Backend.Online(), Caps: f.Caps(), Lyrics: []string{}}
	if st == nil {
		return n
	}
	n.HasSong, n.Title, n.SongID, n.Next = st.Title != "", st.Title, st.SongID, st.Next
	n.Position, n.Seconds = formatDuration(st.Position), int(st.Position.Round(time.Second)/time.Second)
	n.Key, n.Tempo, n.Volume, n.Mic, n.Echo = st.Key, st.Tempo, st.Volume, st.Mic, st.Echo
	n.Lyrics = append(n.Lyrics, st.Lyrics...)

	// The status carries the song name but not the artist, so fill it in from
	// the song list.
	if st.SongID != "" {
		k := f.lookUp(ctx, []string{st.SongID})[st.SongID]
		n.Artist, n.FavID, n.Fav = k.artist, k.id, k.favorite
		if n.Title == "" {
			n.Title = k.title
		}
	}
	return n
}

// Control runs one transport or mixer action and answers with the new state:
// "pause", "stop", "next", "skip", "repeat", "key", "tempo", "reset-key",
// "reset-tempo", "volume", "mic", "reverb" or "melody". The key and the tempo
// move by amount, and the volumes are set to it; mic picks the microphone.
//
// A missing echo is not a failure the user should see: the command was sent,
// and an error would leave the button looking dead. Only a genuinely broken
// connection is worth reporting.
func (f Flows) Control(ctx context.Context, action string, amount, mic int) (Now, error) {
	pressed, cancel := press(ctx)
	defer cancel()
	err := f.Backend.Control(pressed, action, amount, mic)
	if err != nil && !errors.Is(err, ErrNotAcknowledged) {
		return Now{}, f.fail(err)
	}
	if err != nil {
		f.log().Debug("no echo for control command", "action", action, "error", err)
	}
	// Give the machine a moment to report the new state.
	time.Sleep(settle)
	return f.Now(context.WithoutCancel(ctx)), nil
}

// Nudge moves one mixer control by one step, up for a direction above zero and
// down otherwise: "key", "tempo", "volume", "mic" or "reverb". At the end of
// its range it stays there.
func (f Flows) Nudge(ctx context.Context, control string, direction, mic int) (Now, error) {
	st := f.Backend.Status()
	if st == nil {
		st = &Status{}
	}
	var down, up int
	switch control {
	case "key":
		down, up = ShiftMoves(st.Key, -MaxShift, MaxShift)
	case "tempo":
		down, up = ShiftMoves(st.Tempo, -MaxShift, MaxShift)
	case "volume":
		down, up = VolumeMoves(st.Volume)
	case "mic":
		down, up = VolumeMoves(st.Mic)
	case "reverb":
		down, up = VolumeMoves(st.Echo)
	default:
		return Now{}, f.fail(fmt.Errorf("unknown control %q", control))
	}
	amount := down
	if direction > 0 {
		amount = up
	}
	if amount == 0 && (control == "key" || control == "tempo") {
		return f.Now(ctx), nil
	}
	return f.Control(ctx, control, amount, mic)
}

// ShiftMoves are the amounts that Control takes to move the key or the tempo
// one down and one up. Both take a change, not a level, so the amounts are
// always -1 and 1, except that they are 0 at the end of the range.
func ShiftMoves(value, lo, hi int) (down, up int) {
	down, up = -1, 1
	if value <= lo {
		down = 0
	}
	if value >= hi {
		up = 0
	}
	return down, up
}

// VolumeMoves are the amounts that Control takes to move a volume one down and
// one up. Volumes are levels that the machine snaps to a grid of thirteen
// positions, so each amount is the level one position away from what the machine
// reports.
func VolumeMoves(level int) (down, up int) {
	return protocol.VolumeNudge(level, -1), protocol.VolumeNudge(level, +1)
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}
