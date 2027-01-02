package flows

import (
	"context"
	"errors"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/client"
)

// ErrNoSongList reports a step that needs the song list before there is one.
var ErrNoSongList = errors.New("there is no song list yet")

// SongListFetcher writes the backend's song list to path. progress reports
// the bytes so far and in all; total is 0 while it is unknown, and a fetcher
// that cannot tell may never call it.
type SongListFetcher func(ctx context.Context, path string, progress func(have, total int)) error

// UnitSongList downloads the song list over the device session. The device
// allows one connection at a time, so the download shares the session rather
// than dialing its own.
func UnitSongList(dev *Device) SongListFetcher {
	return func(ctx context.Context, path string, progress func(have, total int)) error {
		return dev.Do(func(c *client.Client) error {
			return catalog.Fetch(ctx, c, path, progress)
		})
	}
}
