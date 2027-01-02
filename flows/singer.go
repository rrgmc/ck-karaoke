package flows

import (
	"context"
	"strings"

	"github.com/rrgmc/ck-karaoke/i18n"
)

// MySongs is this phone's singer at a queue manager, and their requests.
type MySongs struct {
	// Name is empty until the singer is named.
	Name string `json:"name"`
	// Accepting is false while the host has closed requests.
	Accepting bool            `json:"accepting"`
	Requests  []MySongRequest `json:"requests"`
	// Problem is why the rest could not be read, or nil.
	Problem *Error `json:"problem"`
}

// MySongRequest is one of this phone's requests, with what the song list knows
// of the song.
type MySongRequest struct {
	MyRequest
	// Title is empty for a song the song list does not know. Name is the title,
	// or the number in its place.
	Title  string `json:"title"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	// StateText is State in words.
	StateText string `json:"state_text"`
	// CanWithdraw reports whether the song can still be taken back.
	CanWithdraw bool `json:"can_withdraw"`
	// FavID is SongID as a number, for the favorites star; zero when the id
	// is not a number, and then the star is left out.
	FavID int `json:"favorite_id"`
	// Fav reports whether the song is filed in any favorites folder.
	Fav bool `json:"favorite"`
}

// singer returns the backend's Singer, when songs are requested there.
func (f Flows) singer() (Singer, bool) {
	s, ok := f.Backend.(Singer)
	return s, ok && f.Caps().Requests
}

// HasSinger reports whether the backend has a My songs screen to show.
func (f Flows) HasSinger() bool {
	_, ok := f.singer()
	return ok
}

// MySongs reads this phone's singer and their requests.
func (f Flows) MySongs(ctx context.Context) (MySongs, error) {
	s, ok := f.singer()
	if !ok {
		return MySongs{}, f.fail(ErrUnsupported)
	}
	ctx, cancel := context.WithTimeout(ctx, PressTimeout)
	defer cancel()
	me := s.Me(ctx)
	out := MySongs{Name: me.Name, Accepting: me.Accepting, Problem: Fail(f.Lang, me.Err),
		Requests: make([]MySongRequest, len(me.Requests))}
	ids := make([]string, len(me.Requests))
	for i, r := range me.Requests {
		ids[i] = r.SongID
	}
	songs := f.lookUp(ctx, ids)
	for i, r := range me.Requests {
		k := songs[r.SongID]
		out.Requests[i] = MySongRequest{MyRequest: r, Title: k.title, Name: songName(f.Lang, k.title, r.SongID),
			Artist: k.artist, StateText: RequestStateText(f.Lang, r.State, r.Position),
			CanWithdraw: r.State == "waiting" || r.State == "queued", FavID: k.id, Fav: k.favorite}
	}
	return out, nil
}

// RequestStateText says where a request stands. position is its place in the
// queue, or 0.
func RequestStateText(l i18n.Lang, state string, position int) string {
	switch state {
	case "queued":
		if position > 0 {
			return l.T("in the queue, number %d", position)
		}
		return l.T("in the queue")
	case "waiting":
		return l.T("waiting for the host")
	case "played":
		return l.T("sung")
	case "declined":
		return l.T("declined")
	case "withdrawn":
		return l.T("withdrawn")
	}
	return state
}

// NameSinger names this phone's singer.
func (f Flows) NameSinger(ctx context.Context, name string) (Said, error) {
	s, ok := f.singer()
	if !ok {
		return Said{}, f.fail(ErrUnsupported)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Said{}, f.fail(ErrNameEmpty)
	}
	ctx, cancel := press(ctx)
	defer cancel()
	if err := s.SetName(ctx, name); err != nil {
		return Said{}, f.fail(err)
	}
	return Said{ToneGood, f.Lang.T("Hello, %s", name)}, nil
}

// Withdraw takes back one of this phone's requests.
func (f Flows) Withdraw(ctx context.Context, requestID string) error {
	s, ok := f.singer()
	if !ok {
		return f.fail(ErrUnsupported)
	}
	ctx, cancel := press(ctx)
	defer cancel()
	return f.fail(s.Withdraw(ctx, requestID))
}
