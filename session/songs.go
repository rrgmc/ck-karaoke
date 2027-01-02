package session

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/queue/kmclient"
	"github.com/rrgmc/ck-karaoke/queue/remote"
)

// openSongs opens the song list, or returns nil when there is none yet. An
// unusable file is left for the next download or import to replace.
func openSongs(path string, logger *slog.Logger) *catalog.DB {
	if path == "" {
		return nil
	}
	db, err := catalog.Open(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			logger.Warn("song database unusable; it will be downloaded again", "file", path, "error", err)
		} else {
			logger.Info("no song database yet; it will be downloaded", "file", path)
		}
		return nil
	}
	info := db.Info()
	logger.Info("song catalogue ready",
		"file", db.Path(), "songs", info.Songs, "artists", info.Singers, "version", info.DBVersion)
	return db
}

// StagedSuffix names a newer song list waiting for the next start. The one in
// use stays open while the app runs, and Windows cannot replace an open file.
const StagedSuffix = ".new"

// stageSongs downloads the queue manager's song list beside the one in use
// when the two differ, for PromoteSongs to install at the next start.
func stageSongs(ctx context.Context, c *kmclient.Client, path string, logger *slog.Logger) {
	staged := path + StagedSuffix
	changed, err := remote.SyncCatalogueTo(ctx, c, path, staged)
	switch {
	case err != nil:
		logger.Warn("cannot check the song database against the queue manager", "error", err)
	case changed:
		logger.Info("downloaded a newer song database; it is used from the next start", "file", staged)
	default:
		// The queue manager has the list in use, so an older download that
		// is still waiting would only go backwards.
		os.Remove(staged)
	}
}

// PromoteSongs installs a song list that an earlier run left beside the one in
// use, before anything opens it. A staged file that does not verify is dropped.
func PromoteSongs(path string, logger *slog.Logger) {
	if path == "" {
		return
	}
	staged := path + StagedSuffix
	if _, err := os.Stat(staged); err != nil {
		return
	}
	if err := catalog.Verify(staged); err != nil {
		logger.Warn("dropping a damaged song database download", "file", staged, "error", err)
		os.Remove(staged)
		return
	}
	if err := os.Rename(staged, path); err != nil {
		logger.Warn("cannot install the newer song database", "file", staged, "error", err)
		return
	}
	logger.Info("installed the newer song database", "file", path)
}
