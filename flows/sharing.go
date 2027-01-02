package flows

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"rsc.io/qr"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/favorites/qrshare"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// FolderCode is one favorites folder as a code another device can read.
type FolderCode struct {
	Folder favorites.Folder `json:"folder"`
	// Code is the digits. Typing them in works where a camera does not.
	Code string `json:"code"`
	// TooDense marks a folder whose code is valid but larger than a QR code
	// can hold, at somewhere over a thousand songs.
	TooDense bool `json:"too_dense"`
	// QR is the code as a picture, one string of 0 and 1 for each row, 1 being
	// dark. Leave four light modules around it: a reader needs them. It is
	// empty when the code is too dense.
	QR []string `json:"qr"`
	// Problem is why there is no code, such as an empty folder, or nil.
	Problem *Error `json:"problem"`
}

// EncodeQR makes the QR code of a folder code.
//
// Level M rather than L: these are read off a glossy screen at an angle, and
// 15% recovery costs a few modules against a much better chance of a scan
// succeeding first time.
func EncodeQR(code string) (*qr.Code, error) { return qr.Encode(code, qr.M) }

// FolderCode makes the code of one folder.
func (f Flows) FolderCode(ctx context.Context, folder favorites.Folder) (FolderCode, error) {
	ids, err := f.Favorites.SongIDs(ctx, folder.ID)
	if err != nil {
		return FolderCode{}, f.fail(err)
	}
	out := FolderCode{Folder: folder, QR: []string{}}
	if out.Code, err = qrshare.Encode(qrshare.Folder{Name: folder.Name, IDs: ids}); err != nil {
		out.Problem = Fail(f.Lang, err)
		return out, nil
	}
	c, err := EncodeQR(out.Code)
	if err != nil {
		out.TooDense = true
		return out, nil
	}
	for y := range c.Size {
		var row strings.Builder
		for x := range c.Size {
			if c.Black(x, y) {
				row.WriteByte('1')
			} else {
				row.WriteByte('0')
			}
		}
		out.QR = append(out.QR, row.String())
	}
	return out, nil
}

// ReadCode is what a folder code from another device holds. Nothing is written
// until MergeCode.
type ReadCode struct {
	// Code is the code that was read, to hand to MergeCode.
	Code string `json:"code"`
	// Name is the folder it came from. Showing it is how somebody notices that
	// they have read the wrong one.
	Name      string `json:"name"`
	Songs     int    `json:"songs"`
	CountText string `json:"count_text"`
	// Folders are this device's folders, to choose where the songs go.
	// FolderID is the one with the same name, or zero; NewName is then a new
	// folder to offer.
	Folders  []Folder `json:"folders"`
	FolderID int      `json:"folder_id"`
	NewName  string   `json:"new_name"`
}

// ReadCode reads a folder code and says where its songs could go.
//
// Creating a folder is the user's choice, never the code's.
func (f Flows) ReadCode(ctx context.Context, code string) (ReadCode, error) {
	scanned, err := qrshare.Decode(code)
	if err != nil {
		return ReadCode{}, f.fail(err)
	}
	folders, err := f.Favorites.Folders(ctx)
	if err != nil {
		return ReadCode{}, f.fail(err)
	}
	out := ReadCode{Code: code, Name: scanned.Name, Songs: len(scanned.IDs),
		CountText: songCount(f.Lang, len(scanned.IDs)), NewName: scanned.Name,
		Folders: make([]Folder, len(folders))}
	for i, fo := range folders {
		out.Folders[i] = Folder{fo, songCount(f.Lang, fo.Songs)}
		if fo.Name == scanned.Name && out.FolderID == 0 {
			out.FolderID, out.NewName = fo.ID, ""
		}
	}
	return out, nil
}

// MismatchText warns that a code goes into a folder with another name. That is
// not an error, since merging one folder into another is a fair thing to want,
// but it is also what reading the wrong code looks like.
func MismatchText(lang i18n.Lang, from, into string) string {
	if from == "" || from == into {
		return ""
	}
	plain := strings.NewReplacer("<strong>", "", "</strong>", "").
		Replace(lang.T("This code came from <strong>%s</strong>, and you are adding it to <strong>%s</strong>."))
	return fmt.Sprintf(plain, from, into)
}

// Merged is what adding a code to a folder did: what arrived, what was already
// here, and what this device cannot show.
type Merged struct {
	Folder   string `json:"folder"`
	FolderID int    `json:"folder_id"`
	Scanned  int    `json:"scanned"`
	Added    int    `json:"added"`
	Already  int    `json:"already"`
	// Unknown counts ids this song list does not carry. They are deliberately
	// not stored: folder counts come from the favorites database while the
	// listing is filtered through the song list, so keeping an id nothing can
	// display would make a folder claim more songs than it shows.
	Unknown int `json:"unknown"`
	// Text says what was added, and UnknownText what was left out, if anything.
	Text        string `json:"text"`
	UnknownText string `json:"unknown_text"`
}

// MergeCode adds the songs of a folder code to a folder. Nothing is removed, so
// repeating it changes nothing.
func (f Flows) MergeCode(ctx context.Context, code string, folderID int) (Merged, error) {
	scanned, err := qrshare.Decode(code)
	if err != nil {
		return Merged{}, f.fail(err)
	}
	folder, err := f.Favorites.Folder(ctx, folderID)
	if err != nil {
		return Merged{}, f.fail(err)
	}
	return f.merge(ctx, scanned, folder)
}

// MergeCodeAsNew is MergeCode into the folder the code names, which is created
// when it does not exist.
func (f Flows) MergeCodeAsNew(ctx context.Context, code string) (Merged, error) {
	scanned, err := qrshare.Decode(code)
	if err != nil {
		return Merged{}, f.fail(err)
	}
	folder, _, err := f.Favorites.EnsureFolder(ctx, scanned.Name)
	if err != nil {
		return Merged{}, f.fail(err)
	}
	return f.merge(ctx, scanned, folder)
}

func (f Flows) merge(ctx context.Context, scanned qrshare.Folder, folder favorites.Folder) (Merged, error) {
	keep, err := f.keepKnown(ctx, scanned.IDs)
	if err != nil {
		return Merged{}, f.fail(err)
	}
	added, err := f.Favorites.AddSongs(ctx, folder.ID, keep)
	if err != nil {
		f.log().Error("merging favorites", "folder", folder.ID, "songs", len(keep), "error", err)
		return Merged{}, f.fail(err)
	}
	out := Merged{
		Folder: folder.Name, FolderID: folder.ID, Scanned: len(scanned.IDs),
		Added: added, Already: len(keep) - added, Unknown: len(scanned.IDs) - len(keep),
	}
	out.Text = addedText(f.Lang, out.Added) + alreadyText(f.Lang, out.Already)
	out.UnknownText = unknownText(f.Lang, out.Unknown)
	f.log().Info("merged favorites", "folder", folder.Name,
		"scanned", out.Scanned, "added", added, "unknown", out.Unknown)
	return out, nil
}

func addedText(l i18n.Lang, n int) string { return l.N(n, "%d song added", "%d songs added") }

func alreadyText(l i18n.Lang, n int) string {
	if n == 0 {
		return ""
	}
	return l.T(", %d already here", n)
}

func unknownText(l i18n.Lang, n int) string {
	if n == 0 {
		return ""
	}
	return l.N(n, "%d song is not in this device's song list, so it was left out.",
		"%d songs are not in this device's song list, so they were left out.")
}

// keepKnown drops the ids this device's song list cannot show, before they are
// written.
func (f Flows) keepKnown(ctx context.Context, ids []int) ([]int, error) {
	known, err := f.KnownSongs(ctx, ids)
	if err != nil {
		return nil, err
	}
	keep := make([]int, 0, len(ids))
	for _, id := range ids {
		if known[id] {
			keep = append(keep, id)
		}
	}
	return keep, nil
}

// KnownSongs reports which of the ids this device's song list carries. Without
// a song list there is nothing to check against, so it knows them all.
func (f Flows) KnownSongs(ctx context.Context, ids []int) (map[int]bool, error) {
	found, err := f.songsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int]bool, len(ids))
	if found == nil {
		for _, id := range ids {
			out[id] = true
		}
		return out, nil
	}
	for id := range found {
		out[id] = true
	}
	return out, nil
}

// songsByID reads a set of ids out of the song list, and returns a nil map when
// there is no song list at all. That is not the same as one that carries none
// of them, and callers have to tell the two apart.
//
// In batches, because every id becomes a bound parameter and a whole favorites
// database can be thousands of them.
func (f Flows) songsByID(ctx context.Context, ids []int) (map[int]catalog.Song, error) {
	if f.Songs == nil {
		return nil, nil
	}
	out := make(map[int]catalog.Song, len(ids))
	const batch = 500
	for start := 0; start < len(ids); start += batch {
		found, err := f.Songs.Songs(ctx, ids[start:min(start+batch, len(ids))])
		if err != nil {
			return nil, err
		}
		maps.Copy(out, found)
	}
	return out, nil
}

// What a Transfer carries.
const (
	TransferFolder = "folder"
	TransferBackup = "backup"
)

// Transfer is favorites on their way between CK Karaoke and CK Queue Remote on
// one phone. The phone app carries it. Both apps keep separate favorites, and
// the one that receives asks before it adds anything.
type Transfer struct {
	// Kind is TransferFolder, whose Data is a folder code, or TransferBackup,
	// whose Data is a backup file.
	Kind string `json:"kind"`
	Data string `json:"data"`
}

// SendFolder makes the transfer of one folder. A folder too dense for a QR code
// can still be sent.
func (f Flows) SendFolder(ctx context.Context, folder favorites.Folder) (Transfer, error) {
	code, err := f.FolderCode(ctx, folder)
	if err != nil {
		return Transfer{}, err
	}
	if code.Problem != nil {
		return Transfer{}, code.Problem
	}
	return Transfer{TransferFolder, code.Code}, nil
}

// SendBackup makes the transfer of every folder.
func (f Flows) SendBackup(ctx context.Context) (Transfer, error) {
	file, err := f.WriteBackup(ctx)
	if err != nil {
		return Transfer{}, err
	}
	return Transfer{TransferBackup, file.Content}, nil
}

// ErrNothingIncoming is for a transfer that holds nothing, or was already
// added.
var ErrNothingIncoming = errors.New("nothing was received")
