package flows_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/demo"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// The demo's songs: 24 in English, 90001 to 90024, then 16 in Portuguese.
const (
	first      = "90001"
	tenth      = "90010"
	english    = 1
	unknownIDs = "77"
)

// steps works on the demo machine, its song list and an empty favorites
// database.
func steps(t *testing.T) (flows.Flows, *demo.Machine) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "song.db")
	require.NoError(t, catalog.Create(path, "DEMO", demo.Songs()))
	songs, err := catalog.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { songs.Close() })
	favs, err := favorites.Open(filepath.Join(dir, "favorites.db"))
	require.NoError(t, err)
	t.Cleanup(func() { favs.Close() })

	m := demo.New("Me")
	return flows.Flows{Backend: m, Songs: songs, Favorites: favs, Lang: i18n.English}, m
}

// failing is a machine whose commands all answer err.
type failing struct {
	*demo.Machine
	err     error
	offline bool
}

func (f failing) Online() bool { return !f.offline }
func (f failing) SongAction(context.Context, string, string) error {
	return f.err
}
func (f failing) EntryAction(context.Context, string, string) error { return f.err }
func (f failing) Control(context.Context, string, int, int) error   { return f.err }

func codeOf(t *testing.T, err error) flows.Code {
	t.Helper()
	var e *flows.Error
	require.True(t, errors.As(err, &e), "%v is not a *flows.Error", err)
	return e.Code
}

func TestBrowseListsSongsByLanguageLetterAndText(t *testing.T) {
	f, _ := steps(t)
	ctx := t.Context()

	got, err := f.Browse(ctx, flows.BrowseRequest{})
	require.NoError(t, err)
	assert.Equal(t, 40, got.Total)
	assert.Equal(t, "40 songs", got.CountText)
	assert.Equal(t, flows.ModeSongs, got.Mode)
	assert.True(t, got.LanguageFilter)
	assert.True(t, got.LetterFilter)
	assert.Len(t, got.Languages, 2)
	assert.False(t, got.HasMore)

	assert.Equal(t, english, f.DefaultLanguageID(ctx))
	got, err = f.Browse(ctx, flows.BrowseRequest{LanType: english, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, 24, got.Total)
	assert.Len(t, got.Songs, 10)
	assert.True(t, got.HasMore)
	assert.Equal(t, 10, got.NextOffset)

	got, err = f.Browse(ctx, flows.BrowseRequest{Letter: "q", Text: "zzz"})
	require.NoError(t, err)
	assert.Empty(t, got.Songs)
	assert.Equal(t, "No songs starting with Q match “zzz”.", got.EmptyText)
}

func TestBrowseOpensAnArtist(t *testing.T) {
	f, _ := steps(t)
	artists, err := f.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeArtists, Text: "left socks"})
	require.NoError(t, err)
	require.Len(t, artists.Artists, 1)
	assert.Equal(t, "4 songs", artists.Artists[0].CountText)

	got, err := f.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeArtists, ArtistID: artists.Artists[0].ID, Letter: "Z"})
	require.NoError(t, err)
	assert.Equal(t, 4, got.Total, "the letter does not narrow an artist")
	assert.Equal(t, "Seven Left Socks", got.Title)
	assert.Equal(t, "Search within Seven Left Socks", got.Placeholder)

	got, err = f.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeArtists, ArtistID: 9999})
	require.NoError(t, err)
	assert.Zero(t, got.ArtistID)
	assert.Equal(t, "10 artists", got.CountText)
}

func TestBrowseOpensAFolder(t *testing.T) {
	f, _ := steps(t)
	ctx := t.Context()
	folder, err := f.Favorites.CreateFolder(ctx, "Party")
	require.NoError(t, err)

	got, err := f.Browse(ctx, flows.BrowseRequest{FolderID: folder.ID})
	require.NoError(t, err)
	assert.Empty(t, got.Songs, "an empty folder lists nothing, not everything")
	assert.Equal(t, "This folder is empty. Star a song to file it here.", got.EmptyText)

	// 90030 is Portuguese: a folder ignores the language.
	_, err = f.Favorites.AddSongs(ctx, folder.ID, []int{90001, 90030})
	require.NoError(t, err)
	got, err = f.Browse(ctx, flows.BrowseRequest{FolderID: folder.ID, LanType: english})
	require.NoError(t, err)
	require.Len(t, got.Songs, 2)
	assert.True(t, got.Songs[0].Favorite)
	assert.Equal(t, flows.ModeFavorites, got.Mode)
	assert.False(t, got.LanguageFilter)

	got, err = f.Browse(ctx, flows.BrowseRequest{Mode: flows.ModeFavorites, Text: "PAR"})
	require.NoError(t, err)
	require.Len(t, got.Folders, 1)
	assert.Equal(t, "2 songs", got.Folders[0].CountText)
}

func TestBrowseWithoutASongListHasOnlyFolders(t *testing.T) {
	f, _ := steps(t)
	f.Songs = nil
	_, err := f.Browse(t.Context(), flows.BrowseRequest{})
	assert.Equal(t, flows.CodeNoSongList, codeOf(t, err))
	got, err := f.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeFavorites})
	require.NoError(t, err)
	assert.NotEmpty(t, got.Folders)
	assert.Zero(t, f.DefaultLanguageID(t.Context()))
}

// An app that reads JSON gets a list where it expects one, never null, and the
// fields of a song side by side.
func TestBrowseAsJSON(t *testing.T) {
	f, _ := steps(t)
	got, err := f.Browse(t.Context(), flows.BrowseRequest{Text: first})
	require.NoError(t, err)
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	assert.Equal(t, []any{}, out["artists"])
	assert.Equal(t, "songs", out["mode"])
	assert.Equal(t, map[string]any{"id": 90001.0, "title": "ANCHORS IN MY COFFEE", "artist": "Captain Teaspoon",
		"language": "English", "language_id": 1.0, "favorite": false}, out["songs"].([]any)[0])
}

func TestTheQueueNamesItsSongs(t *testing.T) {
	f, m := steps(t)
	ctx := t.Context()
	folders, err := f.Favorites.Folders(ctx)
	require.NoError(t, err)
	_, err = f.Favorites.AddSongs(ctx, folders[0].ID, []int{90010})
	require.NoError(t, err)

	got := f.Queue(ctx)
	require.Len(t, got.Entries, 2)
	assert.Equal(t, flows.QueuedSong{Position: 1, EntryID: tenth, SongID: tenth, Title: "STUCK BETWEEN FLOORS",
		Name: "STUCK BETWEEN FLOORS", Artist: "Otto and the Elevators", By: "Ana", FavID: 90010, Fav: true}, got.Entries[0])
	assert.Equal(t, "2 reserved", got.CountText)

	other := f.DescribeQueue(ctx, &flows.Queue{Total: 9, Start: 7, Entries: []flows.QueueEntry{{SongID: unknownIDs}, {SongID: "x"}}})
	assert.Equal(t, "Song 77", other.Entries[0].Name)
	assert.Empty(t, other.Entries[0].Title)
	assert.Equal(t, 8, other.Entries[0].Position)
	assert.Zero(t, other.Entries[1].FavID)

	f.Backend = failing{Machine: m, offline: true}
	assert.True(t, f.Queue(ctx).Offline)
}

func TestQueueingASongSaysWhatHappened(t *testing.T) {
	f, m := steps(t)
	done, err := f.SongAction(t.Context(), "reserve", first)
	require.NoError(t, err)
	assert.Equal(t, flows.SongDone{Action: "reserve", SongID: first, Acknowledged: true, Label: "queued",
		Said: flows.Said{Tone: flows.ToneGood, Text: "Queued: ANCHORS IN MY COFFEE"}}, done)
	assert.Len(t, m.Queue().Entries, 3)

	require.NoError(t, f.EntryAction(t.Context(), "up", first))
	assert.Equal(t, first, m.Queue().Entries[1].SongID)

	_, err = f.SongAction(t.Context(), "reserve", "../1")
	assert.Equal(t, flows.CodeFailed, codeOf(t, err))

	f.Backend = failing{Machine: m, err: flows.ErrNotAcknowledged}
	done, err = f.SongAction(t.Context(), "play", unknownIDs)
	require.NoError(t, err)
	assert.False(t, done.Acknowledged)
	assert.Equal(t, "sent", done.Label)
	assert.Equal(t, flows.Said{Tone: flows.ToneInfo, Text: "Now playing: Song 77 (not acknowledged)"}, done.Said)
	assert.NoError(t, f.EntryAction(t.Context(), "remove", first))

	f.Backend = failing{Machine: m, err: flows.ErrRequestsClosed}
	_, err = f.SongAction(t.Context(), "request", first)
	assert.Equal(t, flows.CodeRequestsClosed, codeOf(t, err))
	assert.Equal(t, flows.CodeRequestsClosed, codeOf(t, f.EntryAction(t.Context(), "up", first)))
}

// A command goes out even when the screen that asked for it is gone.
func TestAPressOutlivesItsScreen(t *testing.T) {
	f, m := steps(t)
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	f.Backend = checksContext{m}
	_, err := f.SongAction(gone, "reserve", first)
	assert.NoError(t, err)
	assert.NoError(t, f.EntryAction(gone, "up", first))
}

// checksContext refuses a command whose context has ended.
type checksContext struct{ *demo.Machine }

func (c checksContext) SongAction(ctx context.Context, action, songID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.Machine.SongAction(ctx, action, songID)
}

func (c checksContext) EntryAction(ctx context.Context, action, entryID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.Machine.EntryAction(ctx, action, entryID)
}

func TestNowNamesTheArtistAndTheStar(t *testing.T) {
	f, m := steps(t)
	now := f.Now(t.Context())
	assert.True(t, now.Online)
	assert.True(t, now.HasSong)
	assert.Equal(t, "Captain Teaspoon", now.Artist)
	assert.Equal(t, 90001, now.FavID)
	assert.Equal(t, "0:00", now.Position)
	assert.Len(t, now.Lyrics, 2)

	now, err := f.Control(t.Context(), "stop", 0, 1)
	require.NoError(t, err)
	assert.False(t, now.HasSong)
	assert.NotEmpty(t, now.Next)

	got := f.DescribeNow(t.Context(), &flows.Status{SongID: tenth, Position: 65400 * time.Millisecond})
	assert.Equal(t, "STUCK BETWEEN FLOORS", got.Title)
	assert.Equal(t, "1:05", got.Position)
	assert.Equal(t, 65, got.Seconds)
	assert.Equal(t, []string{}, f.DescribeNow(t.Context(), nil).Lyrics)

	f.Backend = failing{Machine: m, err: flows.ErrNotAcknowledged}
	_, err = f.Control(t.Context(), "pause", 0, 1)
	assert.NoError(t, err, "a missing echo is not a failure")
	f.Backend = failing{Machine: m, err: flows.ErrOffline}
	_, err = f.Control(t.Context(), "pause", 0, 1)
	assert.Equal(t, flows.CodeOffline, codeOf(t, err))
}

func TestNudgeMovesOneStep(t *testing.T) {
	f, m := steps(t)
	before := f.Now(t.Context())
	now, err := f.Nudge(t.Context(), "key", 1, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, now.Key)
	now, err = f.Nudge(t.Context(), "tempo", -1, 1)
	require.NoError(t, err)
	assert.Equal(t, -1, now.Tempo)
	now, err = f.Nudge(t.Context(), "volume", 1, 1)
	require.NoError(t, err)
	assert.Greater(t, now.Volume, before.Volume)
	now, err = f.Nudge(t.Context(), "reverb", -1, 1)
	require.NoError(t, err)
	assert.Less(t, now.Echo, before.Echo)

	require.NoError(t, m.Control(t.Context(), "key", flows.MaxShift, 1))
	now, err = f.Nudge(t.Context(), "key", 1, 1)
	require.NoError(t, err)
	assert.Equal(t, flows.MaxShift, now.Key)
	_, err = f.Nudge(t.Context(), "bass", 1, 1)
	assert.Error(t, err)
}

func TestFilingASongInAFolder(t *testing.T) {
	f, _ := steps(t)
	ctx := t.Context()
	folder, said, err := f.CreateFolder(ctx, "  Party ")
	require.NoError(t, err)
	assert.Equal(t, "Party", folder.Name)
	assert.Equal(t, "Created Party", said.Text)
	_, _, err = f.CreateFolder(ctx, "party")
	assert.Equal(t, flows.CodeFolderDuplicate, codeOf(t, err))

	said, err = f.ToggleFavorite(ctx, folder.ID, 90001)
	require.NoError(t, err)
	assert.Equal(t, flows.Said{Tone: flows.ToneGood, Text: "Added to Party"}, said)
	assert.True(t, f.IsFavorite(ctx, 90001))

	p, err := f.FolderPicker(ctx, 90001)
	require.NoError(t, err)
	assert.Equal(t, "ANCHORS IN MY COFFEE", p.Title)
	assert.True(t, p.Favorite)
	assert.False(t, p.AllowDelete)
	for _, row := range p.Folders {
		assert.Equal(t, row.ID == folder.ID, row.In, row.Name)
	}
	p, err = f.FolderPicker(ctx, 77)
	require.NoError(t, err)
	assert.Equal(t, "Song 77", p.Title)

	said, err = f.RenameFolder(ctx, folder.ID, "Night")
	require.NoError(t, err)
	assert.Equal(t, "Renamed to Night", said.Text)
	said, err = f.RemoveFavorite(ctx, folder.ID, 90001)
	require.NoError(t, err)
	assert.Equal(t, "Removed from Night", said.Text)
	assert.False(t, f.IsFavorite(ctx, 90001))
}

func TestDeletingAFolderNeedsTheSetting(t *testing.T) {
	f, _ := steps(t)
	ctx := t.Context()
	folder, _, err := f.CreateFolder(ctx, "Party")
	require.NoError(t, err)
	_, err = f.DeleteFolder(ctx, folder.ID)
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))

	f.AllowFolderDelete = true
	said, err := f.DeleteFolder(ctx, folder.ID)
	require.NoError(t, err)
	assert.Equal(t, "Deleted Party", said.Text)
}

// Two devices: what one shows, the other reads and adds.
func TestAFolderTravelsAsACode(t *testing.T) {
	from, _ := steps(t)
	to, _ := steps(t)
	ctx := t.Context()
	party, _, err := from.CreateFolder(ctx, "Party")
	require.NoError(t, err)

	empty, err := from.FolderCode(ctx, party)
	require.NoError(t, err)
	require.NotNil(t, empty.Problem)
	assert.Equal(t, flows.CodeNothingToShare, empty.Problem.Code)
	_, err = from.SendFolder(ctx, party)
	assert.Equal(t, flows.CodeNothingToShare, codeOf(t, err))

	_, err = from.Favorites.AddSongs(ctx, party.ID, []int{77, 90001, 90002})
	require.NoError(t, err)
	code, err := from.FolderCode(ctx, party)
	require.NoError(t, err)
	assert.False(t, code.TooDense)
	require.NotEmpty(t, code.QR)
	assert.Len(t, code.QR[0], len(code.QR), "a QR code is a square")
	assert.True(t, strings.HasPrefix(code.QR[0], "11111110"), "it starts with a finder pattern")

	sent, err := from.SendFolder(ctx, party)
	require.NoError(t, err)
	assert.Equal(t, flows.Transfer{Kind: flows.TransferFolder, Data: code.Code}, sent)

	read, err := to.ReadCode(ctx, code.Code)
	require.NoError(t, err)
	assert.Equal(t, "Party", read.Name)
	assert.Equal(t, "3 songs", read.CountText)
	assert.Equal(t, "Party", read.NewName)
	assert.Zero(t, read.FolderID)

	done, err := to.MergeCodeAsNew(ctx, code.Code)
	require.NoError(t, err)
	assert.Equal(t, 2, done.Added)
	assert.Equal(t, "2 songs added", done.Text)
	assert.Equal(t, 1, done.Unknown)
	assert.Contains(t, done.UnknownText, "1 song is not in this device's song list")

	read, err = to.ReadCode(ctx, code.Code)
	require.NoError(t, err)
	assert.Equal(t, done.FolderID, read.FolderID)
	assert.Empty(t, read.NewName)
	again, err := to.MergeCode(ctx, code.Code, done.FolderID)
	require.NoError(t, err)
	assert.Equal(t, "0 songs added, 2 already here", again.Text)

	_, err = to.ReadCode(ctx, "12")
	assert.Equal(t, flows.CodeBadShareCode, codeOf(t, err))
	_, err = to.MergeCode(ctx, code.Code, 9999)
	assert.Equal(t, flows.CodeNoFolder, codeOf(t, err))
}

func TestAFolderTooLargeForAQRCode(t *testing.T) {
	f, _ := steps(t)
	f.Songs = nil
	folder, _, err := f.CreateFolder(t.Context(), "Everything")
	require.NoError(t, err)
	ids := make([]int, 2000)
	for i := range ids {
		ids[i] = 1000 + 7*i
	}
	_, err = f.Favorites.AddSongs(t.Context(), folder.ID, ids)
	require.NoError(t, err)
	code, err := f.FolderCode(t.Context(), folder)
	require.NoError(t, err)
	assert.True(t, code.TooDense)
	assert.NotEmpty(t, code.Code)
	assert.Empty(t, code.QR)
}

func TestMismatchTextHasNoMarkup(t *testing.T) {
	assert.Equal(t, "This code came from Rock, and you are adding it to Party.",
		flows.MismatchText(i18n.English, "Rock", "Party"))
	assert.Empty(t, flows.MismatchText(i18n.English, "Rock", "Rock"))
	assert.NotContains(t, flows.MismatchText(i18n.Portuguese, "A", "B"), "<")
}

func TestABackupRestoresOnAnotherDevice(t *testing.T) {
	from, _ := steps(t)
	to, _ := steps(t)
	ctx := t.Context()
	party, _, err := from.CreateFolder(ctx, "Party")
	require.NoError(t, err)
	_, err = from.Favorites.AddSongs(ctx, party.ID, []int{77, 90001, 90002})
	require.NoError(t, err)

	contents, err := from.BackupContents(ctx)
	require.NoError(t, err)
	assert.Len(t, contents.Folders, 1, "an empty folder is left out")
	assert.Equal(t, "3 songs in 1 folder", contents.Text)

	file, err := from.WriteBackup(ctx)
	require.NoError(t, err)
	assert.Equal(t, contents.Filename, file.Name)
	assert.Contains(t, file.Content, "ANCHORS IN MY COFFEE")
	sent, err := from.SendBackup(ctx)
	require.NoError(t, err)
	assert.Equal(t, flows.TransferBackup, sent.Kind)

	read, err := to.ReadBackup(sent.Data)
	require.NoError(t, err)
	assert.Equal(t, flows.BackupRead{Folders: 1, Songs: 3, Text: "3 songs in 1 folder"}, read)
	done, err := to.RestoreBackup(ctx, sent.Data)
	require.NoError(t, err)
	assert.Equal(t, "2 songs added", done.Text)
	assert.Equal(t, "3 read from 1 folder, 1 folder created", done.Detail)
	assert.NotEmpty(t, done.UnknownText)
	done, err = to.RestoreBackup(ctx, sent.Data)
	require.NoError(t, err)
	assert.Equal(t, "3 read from 1 folder, 2 already here", done.Detail)

	_, err = to.ReadBackup("<html/>")
	assert.Equal(t, flows.CodeBadBackup, codeOf(t, err))
	_, err = to.RestoreBackup(ctx, strings.Repeat(" ", flows.MaxBackup+1))
	assert.Equal(t, flows.CodeBackupTooLarge, codeOf(t, err))
	assert.Contains(t, flows.ErrorText(i18n.English, err), "larger than 8 MB")
}
