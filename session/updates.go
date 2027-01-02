package session

import (
	"context"
	"reflect"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Kind is what an update is about.
type Kind string

const (
	KindApp          Kind = "app"
	KindConnection   Kind = "connection"
	KindNow          Kind = "now"
	KindQueue        Kind = "queue"
	KindSongList     Kind = "song_list"
	KindMySongs      Kind = "my_songs"
	KindEvening      Kind = "evening"
	KindAccess       Kind = "access"
	KindUpdateNotice Kind = "update_notice"
	KindPreferences  Kind = "preferences"
	KindNotice       Kind = "notice"
)

// everything is what TellAll tells, in this order.
var everything = []Kind{
	KindPreferences, KindApp, KindSongList, KindConnection, KindNow, KindQueue,
	KindMySongs, KindEvening, KindAccess, KindUpdateNotice,
}

// Update is something that changed. Kind names the one field that is set, and
// that field holds the whole of it: a screen replaces what it had.
type Update struct {
	Kind Kind `json:"kind"`

	App        *AppState         `json:"app,omitempty"`
	Connection *flows.Connection `json:"connection,omitempty"`
	Now        *flows.Now        `json:"now,omitempty"`
	Queue      *flows.QueueList  `json:"queue,omitempty"`
	SongList   *SongList         `json:"song_list,omitempty"`
	// MySongs, Evening and Access are told only while the app has those
	// screens; see AppState.
	MySongs *flows.MySongs `json:"my_songs,omitempty"`
	Evening *flows.Evening `json:"evening,omitempty"`
	Access  *flows.Access  `json:"access,omitempty"`
	// UpdateNotice has no Version when there is nothing to show.
	UpdateNotice *flows.UpdateNotice `json:"update_notice,omitempty"`
	Preferences  *Preferences        `json:"preferences,omitempty"`
	// Notice is a sentence to show for a moment.
	Notice *flows.Said `json:"notice,omitempty"`
}

// Next waits for the next update and returns it. It returns ctx's error when
// ctx ends, and a *flows.Error with flows.CodeClosed once the session closes.
//
// Only the newest state of each kind waits here. The first updates after Open
// tell everything. Call Next from one goroutine at a time, in a loop.
func (s *Session) Next(ctx context.Context) (Update, error) {
	for {
		if s.ctx.Err() != nil {
			return Update{}, s.closedError()
		}
		if err := ctx.Err(); err != nil {
			return Update{}, err
		}
		if kind, ok := s.out.take(); ok {
			if u, ok := s.update(ctx, kind); ok {
				return u, nil
			}
			continue
		}
		select {
		case <-ctx.Done():
			return Update{}, ctx.Err()
		case <-s.ctx.Done():
		case <-s.out.wake:
		}
	}
}

// TellAll makes Next tell everything again, for a screen that starts anew.
func (s *Session) TellAll() {
	s.mu.Lock()
	clear(s.told)
	s.mu.Unlock()
	s.out.put(everything...)
}

// update reads the present state of a kind. It reports false when there is
// nothing to tell, such as a state equal to the one told last.
func (s *Session) update(ctx context.Context, kind Kind) (Update, bool) {
	c, err := s.enter(ctx)
	if err != nil {
		return Update{}, false
	}
	defer c.leave()

	u := Update{Kind: kind}
	var state any
	switch kind {
	case KindApp:
		v := c.appState()
		u.App, state = &v, v
	case KindConnection:
		v := c.Connection()
		u.Connection, state = &v, v
	case KindNow:
		v := c.Now(c.ctx)
		u.Now, state = &v, v
	case KindQueue:
		v := c.Queue(c.ctx)
		u.Queue, state = &v, v
	case KindSongList:
		v := c.songList()
		u.SongList, state = &v, v
	case KindMySongs:
		if u.MySongs = c.side.lists().mine; u.MySongs != nil {
			state = *u.MySongs
		}
	case KindEvening:
		if u.Evening = c.side.lists().evening; u.Evening != nil {
			state = *u.Evening
		}
	case KindAccess:
		if u.Access = c.side.lists().access; u.Access != nil {
			state = *u.Access
		}
	case KindUpdateNotice:
		v := c.UpdateNotice()
		u.UpdateNotice, state = &v, v
	case KindPreferences:
		v := s.Preferences()
		u.Preferences, state = &v, v
	case KindNotice:
		u.Notice = s.takeNotice(c.Lang)
		return u, u.Notice != nil
	}
	if state == nil {
		return u, false
	}
	if c.ctx.Err() != nil {
		// It may have been read by half. It waits for the next call.
		s.out.put(kind)
		return u, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if last, ok := s.told[kind]; ok && reflect.DeepEqual(last, state) {
		return u, false
	}
	s.told[kind] = state
	return u, true
}

// notify tells a sentence, which is worded when the screen takes it.
func (s *Session) notify(say func(i18n.Lang) (flows.Said, bool)) {
	s.mu.Lock()
	s.notice = say
	s.mu.Unlock()
	s.out.put(KindNotice)
}

func (s *Session) takeNotice(lang i18n.Lang) *flows.Said {
	s.mu.Lock()
	say := s.notice
	s.notice = nil
	s.mu.Unlock()
	if say == nil {
		return nil
	}
	if said, ok := say(lang); ok {
		return &said
	}
	return nil
}
