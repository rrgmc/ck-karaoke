package flows

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/rrgmc/ck-karaoke/favorites/xmlbackup"
)

// A backup carries the whole favorites database out as one XML file, and reads
// one back in.
//
// It is the counterpart of a folder code rather than a replacement for it. A
// code moves one folder between two devices in the same room and needs no file,
// no storage and no account. A backup is the whole database, going somewhere it
// can sit for a year, because a phone that is reset or replaced loses its
// favorites outright.
//
// What they share is the guarantee: restoring only ever adds. There is no
// delete path here any more than there is in a merge, and there is not meant to
// be one. So restoring the same file twice is simply the same insert again.

// MaxBackup bounds a backup file to restore. An export of 1,100 songs is under
// 100 KB, so this is two orders of magnitude of room and still small enough
// that a file picked by mistake fails fast.
const MaxBackup = 8 << 20

// ErrBackupTooLarge reports a file larger than MaxBackup.
var ErrBackupTooLarge = errors.New("that file is too large to be a favorites backup")

// BackupContents is what a backup taken now would hold.
type BackupContents struct {
	// Folders leaves out the empty ones, because they are left out of the file:
	// promising four folders and writing three is worse than saying three.
	Folders []Folder `json:"folders"`
	Songs   int      `json:"songs"`
	// Text is "12 songs in 3 folders".
	Text string `json:"text"`
	// Filename is the name to offer for the file.
	Filename string `json:"filename"`
}

// BackupFilename dates the file, because a backup is a thing you take more than
// once.
func BackupFilename(now time.Time) string {
	return "ck-karaoke-favorites-" + now.Format("2006-01-02") + ".xml"
}

// BackupContents describes a backup before it is taken, so an empty database
// says so rather than giving a file with nothing in it.
func (f Flows) BackupContents(ctx context.Context) (BackupContents, error) {
	folders, err := f.Favorites.Folders(ctx)
	if err != nil {
		return BackupContents{}, f.fail(err)
	}
	out := BackupContents{Folders: []Folder{}, Filename: BackupFilename(time.Now())}
	for _, fo := range folders {
		if fo.Songs > 0 {
			out.Folders = append(out.Folders, Folder{fo, songCount(f.Lang, fo.Songs)})
			out.Songs += fo.Songs
		}
	}
	out.Text = f.contentsText(out.Songs, len(out.Folders))
	return out, nil
}

func (f Flows) contentsText(songs, folders int) string {
	return f.Lang.T("%s in %s", songCount(f.Lang, songs), f.Lang.N(folders, "%d folder", "%d folders"))
}

// BackupFile is a backup to save.
type BackupFile struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Folders int    `json:"folders"`
	Songs   int    `json:"songs"`
}

// WriteBackup makes a backup of every folder and every song in it.
func (f Flows) WriteBackup(ctx context.Context) (BackupFile, error) {
	folders, err := f.Favorites.Folders(ctx)
	if err != nil {
		return BackupFile{}, f.fail(err)
	}
	now := time.Now()
	out := xmlbackup.Favorites{Exported: now.UTC().Format(time.RFC3339)}
	if f.Songs != nil {
		out.Catalogue = f.Songs.Info().ProjectName
	}
	for _, folder := range folders {
		ids, err := f.Favorites.SongIDs(ctx, folder.ID)
		if err != nil {
			return BackupFile{}, f.fail(err)
		}
		if len(ids) == 0 {
			continue // an empty folder carries nothing and restores to nothing
		}
		known, err := f.songsByID(ctx, ids)
		if err != nil {
			return BackupFile{}, f.fail(err)
		}
		songs := make([]xmlbackup.Song, len(ids))
		for i, id := range ids {
			// A song the song list cannot name is still written, id alone.
			// Writing preserves and restoring filters, and the difference is
			// deliberate: dropping an id here would lose it for good.
			songs[i] = xmlbackup.Song{ID: id, Title: known[id].Title, Artist: known[id].Artist}
		}
		out.Folders = append(out.Folders, xmlbackup.Folder{Name: folder.Name, Songs: songs})
	}
	var buf bytes.Buffer
	if err := xmlbackup.Marshal(&buf, out); err != nil {
		return BackupFile{}, f.fail(err)
	}
	return BackupFile{Name: BackupFilename(now), Content: buf.String(),
		Folders: len(out.Folders), Songs: out.Songs()}, nil
}

// BackupRead is what a backup file holds, to ask before restoring it.
type BackupRead struct {
	Folders int    `json:"folders"`
	Songs   int    `json:"songs"`
	Text    string `json:"text"`
}

// ReadBackup says what a backup file holds. Nothing is written.
func (f Flows) ReadBackup(content string) (BackupRead, error) {
	read, err := parseBackup(strings.NewReader(content))
	if err != nil {
		return BackupRead{}, f.fail(err)
	}
	return BackupRead{Folders: len(read.Folders), Songs: read.Songs(),
		Text: f.contentsText(read.Songs(), len(read.Folders))}, nil
}

// Restored is what restoring a backup did.
type Restored struct {
	// Folders is how many the file held, Created how many of those were not
	// here.
	Folders int `json:"folders"`
	Created int `json:"created"`
	// Read is the songs in the file; Added, Already and Unknown split what
	// became of them, as in Merged.
	Read    int `json:"read"`
	Added   int `json:"added"`
	Already int `json:"already"`
	Unknown int `json:"unknown"`
	// Text says what was added, Detail what was read, and UnknownText what was
	// left out, if anything.
	Text        string `json:"text"`
	Detail      string `json:"detail"`
	UnknownText string `json:"unknown_text"`
}

// RestoreBackup adds everything in a backup file.
func (f Flows) RestoreBackup(ctx context.Context, content string) (Restored, error) {
	read, err := parseBackup(strings.NewReader(content))
	if err != nil {
		return Restored{}, f.fail(err)
	}
	return f.Restore(ctx, read)
}

func parseBackup(r *strings.Reader) (xmlbackup.Favorites, error) {
	if r.Len() > MaxBackup {
		return xmlbackup.Favorites{}, ErrBackupTooLarge
	}
	return xmlbackup.Parse(io.Reader(r))
}

// Restore adds every folder of a backup, creating the folders it does not find.
// It only adds, so running it twice is the same insert again.
func (f Flows) Restore(ctx context.Context, read xmlbackup.Favorites) (Restored, error) {
	out, err := f.restore(ctx, read)
	if err != nil {
		f.log().Error("restoring a favorites backup", "error", err)
		return Restored{}, f.fail(err)
	}
	l := f.Lang
	out.Text = addedText(l, out.Added)
	out.Detail = l.N(out.Folders, "%[2]d read from %[1]d folder", "%[2]d read from %[1]d folders", out.Read) +
		alreadyText(l, out.Already)
	if out.Created > 0 {
		out.Detail += l.N(out.Created, ", %d folder created", ", %d folders created")
	}
	out.UnknownText = unknownText(l, out.Unknown)
	f.log().Info("restored a favorites backup", "folders", out.Folders, "created", out.Created,
		"read", out.Read, "added", out.Added, "unknown", out.Unknown)
	return out, nil
}

func (f Flows) restore(ctx context.Context, read xmlbackup.Favorites) (Restored, error) {
	out := Restored{Folders: len(read.Folders), Read: read.Songs()}
	for _, folder := range read.Folders {
		target, created, err := f.Favorites.EnsureFolder(ctx, folder.Name)
		if err != nil {
			return out, fmt.Errorf("folder %q: %w", folder.Name, err)
		}
		if created {
			out.Created++
		}
		ids := make([]int, len(folder.Songs))
		for i, song := range folder.Songs {
			ids[i] = song.ID
		}
		keep, err := f.keepKnown(ctx, ids)
		if err != nil {
			return out, err
		}
		out.Unknown += len(ids) - len(keep)
		added, err := f.Favorites.AddSongs(ctx, target.ID, keep)
		if err != nil {
			return out, fmt.Errorf("folder %q: %w", folder.Name, err)
		}
		out.Added += added
		out.Already += len(keep) - added
	}
	return out, nil
}
