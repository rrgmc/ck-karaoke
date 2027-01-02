package flows

import (
	"context"
	"strings"
)

// Evening is what the host runs the evening with.
type Evening struct {
	// Accepting reports whether phones may request songs.
	Accepting bool           `json:"accepting"`
	Waiting   []WaitingSong  `json:"waiting"`
	Singers   []EveningGuest `json:"singers"`
	// Problem is why the rest could not be read, or nil.
	Problem *Error `json:"problem"`
}

// WaitingSong is a request waiting for the host.
type WaitingSong struct {
	HostRequest
	// Title is empty for a song the song list does not know. Name is the title,
	// or the number in its place.
	Title  string `json:"title"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
}

// EveningGuest is one of the evening's singers.
type EveningGuest struct {
	HostSinger
	// Shown is the name, or what to show in its place.
	Shown string `json:"shown"`
}

func (f Flows) host() (Host, bool) {
	h, ok := f.Backend.(Host)
	return h, ok && h.HostAllowed()
}

// HasHost reports whether this app holds the host level, and so has a Host
// screen to show.
func (f Flows) HasHost() bool {
	_, ok := f.host()
	return ok
}

// Evening reads the requests waiting for the host and the singers.
func (f Flows) Evening(ctx context.Context) (Evening, error) {
	h, ok := f.host()
	if !ok {
		return Evening{}, f.fail(ErrUnsupported)
	}
	ctx, cancel := context.WithTimeout(ctx, PressTimeout)
	defer cancel()
	view := h.HostView(ctx)
	out := Evening{Accepting: view.Accepting, Problem: Fail(f.Lang, view.Err),
		Waiting: make([]WaitingSong, len(view.Waiting)), Singers: make([]EveningGuest, len(view.Singers))}
	ids := make([]string, len(view.Waiting))
	for i, r := range view.Waiting {
		ids[i] = r.SongID
	}
	songs := f.lookUp(ctx, ids)
	for i, r := range view.Waiting {
		k := songs[r.SongID]
		out.Waiting[i] = WaitingSong{HostRequest: r, Title: k.title, Name: songName(f.Lang, k.title, r.SongID), Artist: k.artist}
	}
	for i, s := range view.Singers {
		out.Singers[i] = EveningGuest{HostSinger: s, Shown: s.Name}
		if s.Name == "" {
			out.Singers[i].Shown = f.Lang.T("No name yet")
		}
	}
	return out, nil
}

// HostAction runs one of the host's actions; see Host.
func (f Flows) HostAction(ctx context.Context, action, id, value string) error {
	h, ok := f.host()
	if !ok {
		return f.fail(ErrUnsupported)
	}
	value = strings.TrimSpace(value)
	if action == "add-singer" && value == "" {
		return f.fail(ErrNameEmpty)
	}
	ctx, cancel := press(ctx)
	defer cancel()
	return f.fail(h.HostAction(ctx, action, id, value))
}
