package flows

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// MaxSongList bounds an imported song list. The device's file is a few
// megabytes; this leaves a wide margin and still refuses a video picked by
// mistake before it fills the disk.
const MaxSongList = 64 << 20

// Errors about the song list.
var (
	// ErrNoSongList reports a step that needs the song list before there is
	// one.
	ErrNoSongList = errors.New("there is no song list yet")
	// ErrSongListDownload: the download failed.
	ErrSongListDownload = errors.New("the song list download failed")
	// ErrSongListTooLarge and ErrNotSongList refuse a file to import.
	ErrSongListTooLarge = errors.New("the file is too large to be a song list")
	ErrNotSongList      = errors.New("the file is not a song list")
	// ErrNoFile: there was no file to import.
	ErrNoFile = errors.New("no file was chosen")
)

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

// SongList holds the app's song list and brings it in when there is none.
//
// The song list is the device's own song database. It normally comes from the
// device over the session, the first time one comes up, or for CK Queue Remote
// from the queue manager. A copy of the file can be imported instead, so an app
// that has never reached a device still has a way to a song list.
//
// The list only ever goes from absent to present: there is no replacing one
// that is loaded, so a caller may read it twice without holding a lock.
//
// Set the fields before the first use. The zero value holds a list and brings
// none in.
type SongList struct {
	// Path is where a downloaded or imported list is written. Empty offers
	// neither.
	Path string
	// Fetcher downloads the list. Nil downloads nothing.
	Fetcher SongListFetcher
	// From names where the list comes from, for the log. Optional.
	From func() string
	// Changed runs after State changed. Optional.
	Changed func()
	Logger  *slog.Logger

	db atomic.Pointer[catalog.DB]

	mu      sync.Mutex
	state   SongListState
	closing bool
	// stop cancels the download under way, and work counts what Close waits
	// for.
	stop context.CancelFunc
	work sync.WaitGroup
}

// SongListState is how far the song list is.
type SongListState struct {
	// Ready is set once a list that arrived while the app ran is loaded.
	Ready bool `json:"ready"`
	// Downloading is true while the list arrives. Have and Total are the bytes
	// so far and in all; Total is 0 until it is known, and then Percent is the
	// progress.
	Downloading bool `json:"downloading"`
	Have        int  `json:"have"`
	Total       int  `json:"total"`
	Percent     int  `json:"percent"`
	// Err is why the last download failed.
	Err error `json:"-"`
}

// SongListText says, while there is no song list, that it arrives or where it
// comes from: the queue manager, or else the unit.
func SongListText(lang i18n.Lang, fromQueue, downloading bool) string {
	switch {
	case fromQueue && downloading:
		return lang.T("Downloading the song list from the queue manager…")
	case fromQueue:
		return lang.T("The song list comes from the queue manager. It downloads by itself the first time this app reaches one, which takes a few seconds.")
	case downloading:
		return lang.T("Downloading the song list from the karaoke device…")
	}
	return lang.T("The song list comes from the karaoke device. It downloads by itself the first time this app connects to one, which takes a few seconds.")
}

// Load returns the song list, or nil while there is none.
func (l *SongList) Load() *catalog.DB { return l.db.Load() }

// Store puts a list in place, without a word to Changed. It is for one that is
// there from the start.
func (l *SongList) Store(db *catalog.DB) { l.db.Store(db) }

// State returns the current state.
func (l *SongList) State() SongListState {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.state
}

func (l *SongList) setState(change func(*SongListState)) {
	l.mu.Lock()
	change(&l.state)
	l.mu.Unlock()
	l.changed()
}

func (l *SongList) changed() {
	if l.Changed != nil {
		l.Changed()
	}
}

func (l *SongList) log() *slog.Logger {
	if l.Logger == nil {
		return quiet
	}
	return l.Logger
}

// begin claims one piece of work that Close waits for, unless the list is
// closing.
func (l *SongList) begin(claim func() bool) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closing || !claim() {
		return false
	}
	// Under the lock, so Close cannot start waiting between the check and this.
	l.work.Add(1)
	return true
}

// Fetch downloads the song list, when there is none and nothing is downloading
// it already, and returns at once.
func (l *SongList) Fetch() {
	if l.Load() != nil || l.Path == "" || l.Fetcher == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	if !l.begin(func() bool {
		if l.state.Downloading {
			return false
		}
		l.state, l.stop = SongListState{Downloading: true}, cancel
		return true
	}) {
		cancel()
		return
	}
	l.changed()
	go func() {
		defer l.work.Done()
		defer cancel()
		l.download(ctx)
	}()
}

func (l *SongList) download(ctx context.Context) {
	from := ""
	if l.From != nil {
		from = l.From()
	}
	l.log().Info("downloading the song database", "from", from)
	last := 0
	err := l.Fetcher(ctx, l.Path, func(have, total int) {
		// Told in whole percents: every chunk would be hundreds of updates.
		pct := 0
		if total > 0 {
			pct = have * 100 / total
		}
		if pct == last && have > 0 {
			return
		}
		last = pct
		l.setState(func(st *SongListState) { st.Have, st.Total, st.Percent = have, total, pct })
	})
	if ctx.Err() != nil {
		// Closing: opening the list now would only leave it open, which on
		// Windows keeps the file from being removed.
		return
	}
	var db *catalog.DB
	if err == nil {
		db, err = catalog.Open(l.Path)
	}
	if err != nil {
		l.log().Error("downloading the song database", "error", err)
		l.setState(func(st *SongListState) { *st = SongListState{Err: ErrSongListDownload} })
		return
	}
	l.arrived(db)
}

// arrived puts a list that has just arrived in place.
func (l *SongList) arrived(db *catalog.DB) {
	if !l.db.CompareAndSwap(nil, db) {
		// A download and an import finished together. The first one stays.
		db.Close()
		return
	}
	info := db.Info()
	l.log().Info("song catalogue ready",
		"file", db.Path(), "songs", info.Songs, "artists", info.Singers, "version", info.DBVersion)
	l.setState(func(st *SongListState) { *st = SongListState{Ready: true} })
}

// Import installs a song list file. It is checked the way a download is,
// written beside the destination, and moved into place only once it opens as a
// song list. With a list in place already it is ErrUnsupported.
func (l *SongList) Import(src io.Reader) error {
	if !l.begin(func() bool { return l.Path != "" && l.Load() == nil }) {
		return ErrUnsupported
	}
	defer l.work.Done()
	db, err := installSongList(src, l.Path)
	if err != nil {
		l.log().Warn("importing a song list", "error", err)
		return fmt.Errorf("%w: %v", ErrNotSongList, err)
	}
	l.log().Info("imported a song list")
	l.arrived(db)
	return nil
}

// ImportFile is Import for a file on disk.
func (l *SongList) ImportFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrNoFile, err)
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil {
		return fmt.Errorf("%w: %v", ErrNoFile, err)
	} else if info.Size() > MaxSongList {
		return ErrSongListTooLarge
	}
	return l.Import(file)
}

// Stop ends a download under way and starts no new one.
func (l *SongList) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closing = true
	if l.stop != nil {
		l.stop()
	}
}

// Close stops, waits for what is under way, and closes the song list.
func (l *SongList) Close() {
	l.Stop()
	l.work.Wait()
	if db := l.Load(); db != nil {
		db.Close()
	}
}

// installSongList writes src to path and opens it, leaving nothing behind at
// path unless it is a song list.
func installSongList(src io.Reader, path string) (*catalog.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".song.db-*")
	if err != nil {
		return nil, err
	}
	name := tmp.Name()
	_, copyErr := io.Copy(tmp, src)
	closeErr := tmp.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		os.Remove(name)
		return nil, err
	}
	if err := catalog.Verify(name); err != nil {
		os.Remove(name)
		return nil, err
	}
	// Opened before it is moved into place, because Open is what checks the
	// tables: a valid SQLite file of something else passes Verify.
	db, err := catalog.Open(name)
	if err != nil {
		os.Remove(name)
		return nil, err
	}
	db.Close()
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return nil, fmt.Errorf("installing %s: %w", path, err)
	}
	return catalog.Open(path)
}

// SongListName is the name to offer for a saved copy of the song list.
const SongListName = "song.db"

// SongListFile is the song list's file, to save a copy of it for another
// installation of the app. The demo has none: its list would only confuse the
// app that imports it.
func (f Flows) SongListFile() (string, error) {
	if f.Songs == nil {
		return "", f.fail(ErrNoSongList)
	}
	if f.Caps().Demo {
		return "", f.fail(ErrUnsupported)
	}
	return f.Songs.Path(), nil
}
