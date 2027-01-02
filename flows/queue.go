package flows

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// PressTimeout bounds a single button press.
//
// A command normally round-trips in about 250ms, so anything past this is the
// machine not answering. Waiting longer costs more than a slow button: in a
// browser, a handful of presses at an unresponsive machine would use up the few
// connections it opens to one host, and the whole app would appear to lock up.
const PressTimeout = 3 * time.Second

// entryTimeout bounds moving or removing one queue entry. It is longer than
// PressTimeout because the unit moves a song by removing entries, waiting for
// its queue to show that, and adding them back.
const entryTimeout = 15 * time.Second

// press bounds a command and detaches it from the caller's context.
//
// Detaching matters: tying the command to the screen that asked for it means
// that leaving the screen cancels a command the user asked for. A press of Play
// should reach the machine whether or not its reply is still wanted.
func press(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), PressTimeout)
}

// QueueList is the queue as a screen shows it.
type QueueList struct {
	// Entries may be only the first of them; Total counts them all.
	Entries []QueuedSong `json:"entries"`
	Total   int          `json:"total"`
	// CountText is Total in words.
	CountText string `json:"count_text"`
	// Offline is true when there is no machine to ask for the list.
	Offline bool `json:"offline"`
	// Pending is true while no list has arrived yet, so a screen can say it is
	// loading rather than claim the queue is empty.
	Pending bool         `json:"pending"`
	Caps    Capabilities `json:"caps"`
}

// QueuedSong is one entry of the queue.
type QueuedSong struct {
	// Position counts from 1.
	Position int `json:"position"`
	// EntryID is what EntryAction takes.
	EntryID string `json:"entry_id"`
	SongID  string `json:"song_id"`
	// Title is empty for a song the song list does not know. Name is the title,
	// or the number in its place.
	Title  string `json:"title"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	// By names who reserved it.
	By string `json:"by"`
	// FavID is SongID as a number, for the favorites star; zero when the id
	// is not a number, and then the star is left out.
	FavID int `json:"favorite_id"`
	// Fav reports whether the song is filed in any favorites folder.
	Fav bool `json:"favorite"`
}

// Queue is the list the machine last sent, without asking for a new one.
//
// Querying takes about two seconds, because the unit seems to emit the reserved
// list on its own cadence rather than on demand, so a screen that waited for it
// would feel broken. The unit pushes the list unprompted as well, so this one is
// usually current anyway. Refresher asks for a new one.
func (f Flows) Queue(ctx context.Context) QueueList {
	if !f.Backend.Online() {
		return QueueList{Offline: true, Entries: []QueuedSong{}}
	}
	q := f.Backend.Queue()
	if q == nil {
		return QueueList{Pending: true, Entries: []QueuedSong{}}
	}
	return f.DescribeQueue(ctx, q)
}

// DescribeQueue joins the queue's song ids against the song list, since the
// unit's reserved list carries nothing but numbers.
func (f Flows) DescribeQueue(ctx context.Context, q *Queue) QueueList {
	out := QueueList{Total: q.Total, CountText: f.Lang.T("%d reserved", q.Total),
		Caps: f.Caps(), Entries: make([]QueuedSong, 0, len(q.Entries))}

	ids := make([]string, len(q.Entries))
	for i, e := range q.Entries {
		ids[i] = e.SongID
	}
	known := f.lookUp(ctx, ids)
	for i, e := range q.Entries {
		k := known[e.SongID]
		out.Entries = append(out.Entries, QueuedSong{
			Position: q.Start + i + 1, EntryID: e.EntryID, SongID: e.SongID, By: e.By,
			Title: k.title, Name: songName(f.Lang, k.title, e.SongID), Artist: k.artist,
			FavID: k.id, Fav: k.favorite,
		})
	}
	return out
}

// Caps is the backend's capabilities, or the unit's when there is no backend.
func (f Flows) Caps() Capabilities {
	if f.Backend == nil {
		return Capabilities{}
	}
	return f.Backend.Capabilities()
}

// songName is a song's title, or its number when the song list does not know it.
func songName(lang i18n.Lang, title, id string) string {
	if title != "" {
		return title
	}
	return lang.T("Song %s", id)
}

// known is what the databases say about a song the machine names by number.
type known struct {
	title, artist string
	// id is the number, or zero when the machine's id is not one.
	id       int
	favorite bool
}

// lookUp reads the titles and the stars of several songs. A failed lookup
// leaves every star empty, which is no worse than a list without stars:
// opening the folder picker shows the truth.
func (f Flows) lookUp(ctx context.Context, songIDs []string) map[string]known {
	ids := make([]int, 0, len(songIDs))
	for _, s := range songIDs {
		if id, err := strconv.Atoi(s); err == nil {
			ids = append(ids, id)
		}
	}
	var titles map[int]catalog.Song
	var starred map[int]bool
	if f.Songs != nil {
		titles, _ = f.Songs.Songs(ctx, ids)
	}
	if f.Favorites != nil {
		var err error
		if starred, err = f.Favorites.FavoritedIDs(ctx, ids); err != nil {
			f.log().Error("reading favorites", "error", err)
		}
	}
	out := make(map[string]known, len(songIDs))
	for _, s := range songIDs {
		id, err := strconv.Atoi(s)
		if err != nil {
			continue
		}
		k := known{title: titles[id].Title, artist: titles[id].Artist}
		if id > 0 {
			k.id, k.favorite = id, starred[id]
		}
		out[s] = k
	}
	return out
}

// SongDone is what queueing, playing or removing a song came to.
type SongDone struct {
	Action string `json:"action"`
	SongID string `json:"song_id"`
	// Acknowledged is false when the machine did not confirm the command.
	Acknowledged bool `json:"acknowledged"`
	// Label is one or two words for the song's own row, and Said the sentence.
	Label string `json:"label"`
	Said  Said   `json:"said"`
}

// SongAction queues, plays or removes a song: "reserve", "request",
// "reserve-top", "play" or "remove".
//
// A late echo is not a failure. It is reported honestly though, as "sent"
// rather than "queued", because without the acknowledgment nobody knows.
func (f Flows) SongAction(ctx context.Context, action, songID string) (SongDone, error) {
	id, err := strconv.Atoi(songID)
	if err != nil {
		return SongDone{}, f.fail(fmt.Errorf("bad song id %q", songID))
	}
	pressed, cancel := press(ctx)
	defer cancel()
	err = f.Backend.SongAction(pressed, action, songID)
	if err != nil && !errors.Is(err, ErrNotAcknowledged) {
		return SongDone{}, f.fail(err)
	}

	done := SongDone{Action: action, SongID: songID, Acknowledged: err == nil}
	title := ""
	if f.Songs != nil {
		if song, err := f.Songs.Song(context.WithoutCancel(ctx), id); err == nil {
			title = song.Title
		}
	}
	label, said := f.songActionText(action, songName(f.Lang, title, songID))
	done.Label, done.Said = label, Said{ToneGood, said}
	if err != nil {
		f.log().Debug("no echo for song command", "action", action, "song", songID, "error", err)
		done.Label = f.Lang.T("sent")
		done.Said = Said{ToneInfo, f.Lang.T("%s (not acknowledged)", said)}
	}
	return done, nil
}

func (f Flows) songActionText(action, title string) (label, said string) {
	l := f.Lang
	switch action {
	case "reserve":
		return l.T("queued"), l.T("Queued: %s", title)
	case "request":
		return l.T("requested"), l.T("Requested: %s", title)
	case "reserve-top":
		return l.T("next up"), l.T("Playing next: %s", title)
	case "play":
		return l.T("playing"), l.T("Now playing: %s", title)
	case "remove":
		return l.T("removed"), l.T("Removed: %s", title)
	}
	return l.T("done"), l.T("Done: %s", title)
}

// EntryAction moves one queue entry ("up", "down") or removes it ("remove").
//
// A missing echo is not a failure: the queue shows soon what became of it.
func (f Flows) EntryAction(ctx context.Context, action, entryID string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), entryTimeout)
	defer cancel()
	err := f.Backend.EntryAction(ctx, action, entryID)
	if errors.Is(err, ErrNotAcknowledged) {
		f.log().Debug("no echo for queue command", "action", action, "entry", entryID, "error", err)
		return nil
	}
	return f.fail(err)
}

// Refresher asks the machine for its queue in the background. The answer
// arrives through the backend's OnQueue. It keeps one request in flight, since
// each takes about two seconds.
type Refresher struct{ busy atomic.Bool }

// Refresh asks for the queue, unless a request is under way, and returns at
// once.
func (r *Refresher) Refresh(b Backend, logger *slog.Logger) {
	if !r.busy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer r.busy.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := b.RefreshQueue(ctx); err != nil {
			logger.Debug("queue refresh failed", "error", err)
		}
	}()
}
