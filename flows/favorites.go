package flows

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/rrgmc/ck-karaoke/favorites"
)

// Picker is what the folder picker of one song shows.
type Picker struct {
	SongID  int            `json:"song_id"`
	Title   string         `json:"title"`
	Artist  string         `json:"artist"`
	Folders []PickerFolder `json:"folders"`
	// Favorite reports whether the song is in any of them.
	Favorite bool `json:"favorite"`
	// AllowDelete offers to delete folders.
	AllowDelete bool `json:"allow_delete"`
}

// PickerFolder is one folder of the picker.
type PickerFolder struct {
	favorites.Folder
	// In reports whether the song is filed in it, so a tap files it or takes
	// it out.
	In bool `json:"in"`
}

// FolderPicker reads the folders a song can be filed in.
func (f Flows) FolderPicker(ctx context.Context, songID int) (Picker, error) {
	folders, err := f.Favorites.Folders(ctx)
	if err != nil {
		return Picker{}, f.fail(err)
	}
	in, err := f.Favorites.FoldersForSong(ctx, songID)
	if err != nil {
		return Picker{}, f.fail(err)
	}
	p := Picker{SongID: songID, AllowDelete: f.AllowFolderDelete, Favorite: len(in) > 0,
		Folders: make([]PickerFolder, len(folders))}
	for i, fo := range folders {
		p.Folders[i] = PickerFolder{fo, in[fo.ID]}
	}
	if f.Songs != nil {
		if song, err := f.Songs.Song(ctx, songID); err == nil {
			p.Title, p.Artist = song.Title, song.Artist
		}
	}
	p.Title = songName(f.Lang, p.Title, strconv.Itoa(songID))
	return p, nil
}

// IsFavorite reports whether a song is filed in any folder, for one star. A
// failed lookup leaves the star empty: a tap opens the picker, which reads the
// folders again.
func (f Flows) IsFavorite(ctx context.Context, songID int) bool {
	in, err := f.Favorites.FoldersForSong(ctx, songID)
	if err != nil {
		f.log().Error("reading folders for song", "song", songID, "error", err)
		return false
	}
	return len(in) > 0
}

// ToggleFavorite files a song into a folder, or takes it out again.
func (f Flows) ToggleFavorite(ctx context.Context, folderID, songID int) (Said, error) {
	added, err := f.Favorites.Toggle(ctx, folderID, songID)
	if err != nil {
		f.log().Error("toggling favorite", "folder", folderID, "song", songID, "error", err)
		return Said{}, f.fail(err)
	}
	if added {
		return f.sayFolder(ctx, folderID, ToneGood, f.Lang.T("Added to %s")), nil
	}
	return f.sayFolder(ctx, folderID, ToneInfo, f.Lang.T("Removed from %s")), nil
}

// RemoveFavorite takes a song out of a folder.
func (f Flows) RemoveFavorite(ctx context.Context, folderID, songID int) (Said, error) {
	said := f.sayFolder(ctx, folderID, ToneInfo, f.Lang.T("Removed from %s"))
	if err := f.Favorites.RemoveSong(ctx, folderID, songID); err != nil {
		f.log().Error("removing a favorite", "folder", folderID, "song", songID, "error", err)
		return Said{}, f.fail(err)
	}
	return said, nil
}

// CreateFolder adds a folder.
func (f Flows) CreateFolder(ctx context.Context, name string) (favorites.Folder, Said, error) {
	name = strings.TrimSpace(name)
	folder, err := f.Favorites.CreateFolder(ctx, name)
	if err != nil {
		f.logUnexpected("creating folder", name, err)
		return favorites.Folder{}, Said{}, f.fail(err)
	}
	return folder, Said{ToneGood, f.Lang.T("Created %s", name)}, nil
}

// RenameFolder changes a folder's name.
//
// It does not need AllowFolderDelete: a rename loses nothing, and that setting
// exists to stop a guest destroying a list rather than to keep it tidy. It does
// change the name a folder code carries, so another device stops matching this
// folder by itself; receiving a code offers the folders that do exist.
func (f Flows) RenameFolder(ctx context.Context, folderID int, name string) (Said, error) {
	name = strings.TrimSpace(name)
	if err := f.Favorites.RenameFolder(ctx, folderID, name); err != nil {
		f.logUnexpected("renaming folder", name, err)
		return Said{}, f.fail(err)
	}
	return Said{ToneGood, f.Lang.T("Renamed to %s", name)}, nil
}

// DeleteFolder deletes a folder and what is filed in it. Without
// AllowFolderDelete it is ErrUnsupported.
func (f Flows) DeleteFolder(ctx context.Context, folderID int) (Said, error) {
	if !f.AllowFolderDelete {
		return Said{}, f.fail(ErrUnsupported)
	}
	said := Said{ToneInfo, f.Lang.T("Deleted %s", f.folderName(ctx, folderID))}
	if err := f.Favorites.DeleteFolder(ctx, folderID); err != nil {
		f.logUnexpected("deleting folder", folderID, err)
		return Said{}, f.fail(err)
	}
	return said, nil
}

// logUnexpected logs a failure that is not the user's to fix. A blank or
// duplicate name and the last folder are.
func (f Flows) logUnexpected(what string, folder any, err error) {
	for _, known := range []error{favorites.ErrNoName, favorites.ErrDuplicateName, favorites.ErrLastFolder} {
		if errors.Is(err, known) {
			return
		}
	}
	f.log().Error(what, "folder", folder, "error", err)
}

// sayFolder names a folder in a sentence, which is translated already. A folder that cannot be read says
// nothing: the sentence is not worth an error.
func (f Flows) sayFolder(ctx context.Context, folderID int, tone Tone, sentence string) Said {
	name := f.folderName(ctx, folderID)
	if name == "" {
		return Said{}
	}
	return Said{tone, fmt.Sprintf(sentence, name)}
}

func (f Flows) folderName(ctx context.Context, id int) string {
	folder, err := f.Favorites.Folder(ctx, id)
	if err != nil {
		return ""
	}
	return folder.Name
}
