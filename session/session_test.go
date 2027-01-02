package session_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/demo"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/internal/fakeunit"
	"github.com/rrgmc/ck-karaoke/queue/kmapi"
	"github.com/rrgmc/ck-karaoke/queue/kmapi/kmapitest"
	"github.com/rrgmc/ck-karaoke/session"
)

// wait is how long a test waits for what happens by itself, asking every tick.
const wait, tick = 10 * time.Second, 5 * time.Millisecond

// nowhere is a search that finds nothing, so that no test searches the network.
func nowhere(context.Context) (string, []client.Device, error) {
	return "", nil, errors.New("nothing answered")
}

// at is a search that finds a fake unit.
func at(unit *fakeunit.Unit) session.Search {
	return func(context.Context) (string, []client.Device, error) {
		return unit.Addr, []client.Device{{Addr: unit.Addr}}, nil
	}
}

// open opens a session that ends with the test, in a folder of its own unless
// opts names one.
func open(t *testing.T, opts session.Options) *session.Session {
	t.Helper()
	if opts.Dir == "" {
		opts.Dir = t.TempDir()
	}
	if opts.Resolve == nil {
		opts.Resolve = nowhere
	}
	s, err := session.Open(opts)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Close()) })
	return s
}

// withSongs is a data folder that holds the demo's song list.
func withSongs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, catalog.Create(filepath.Join(dir, "song.db"), "FIXTURE", demo.Songs()))
	return dir
}

// until reads updates until one satisfies want, and returns that one. It drops
// the ones before.
func until(t *testing.T, s *session.Session, want func(session.Update) bool) session.Update {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	for {
		u, err := s.Next(ctx)
		require.NoError(t, err)
		if want(u) {
			return u
		}
	}
}

// drain reads updates for a while, and returns their kinds.
func drain(t *testing.T, s *session.Session) []session.Kind {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	var kinds []session.Kind
	for {
		u, err := s.Next(ctx)
		if errors.Is(err, context.DeadlineExceeded) {
			return kinds
		}
		require.NoError(t, err)
		kinds = append(kinds, u.Kind)
	}
}

func codeOf(t *testing.T, err error) flows.Code {
	t.Helper()
	var e *flows.Error
	require.ErrorAs(t, err, &e)
	return e.Code
}

func TestOpenWithoutAUnit(t *testing.T) {
	s := open(t, session.Options{Languages: []string{"fr-FR", "pt-PT"}})

	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindApp })
	assert.Equal(t, "CK Karaoke", u.App.Name)
	assert.True(t, u.App.OffersDemo)
	assert.False(t, u.App.HasMySongs || u.App.HasHost || u.App.HasAccess)
	u = until(t, s, func(u session.Update) bool { return u.Kind == session.KindSongList })
	assert.False(t, u.SongList.Ready)
	assert.True(t, u.SongList.CanImport)
	u = until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection })
	assert.Equal(t, flows.ReasonSearching, u.Connection.Reason)
	assert.Equal(t, i18n.Portuguese.T("Looking for a karaoke device on this network…"), u.Connection.Said)

	_, err := s.Browse(t.Context(), flows.BrowseRequest{})
	assert.Equal(t, flows.CodeNoSongList, codeOf(t, err))
	_, err = s.SongAction(t.Context(), "reserve", "90001")
	assert.Equal(t, flows.CodeOffline, codeOf(t, err))
	folders, err := s.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeFavorites})
	require.NoError(t, err)
	assert.NotEmpty(t, folders.Folders, "the favorites need no unit")
	assert.Equal(t, "pt-BR", s.Words().Language)
	assert.Equal(t, i18n.Portuguese.T("Queue"), s.Words().Words["Queue"])
}

func TestOpenRefusesWhatCannotWork(t *testing.T) {
	_, err := session.Open(session.Options{})
	assert.Equal(t, flows.CodeFailed, codeOf(t, err))
	_, err = session.Open(session.Options{Dir: t.TempDir(), Backend: "other"})
	assert.Error(t, err)
	_, err = session.Open(session.Options{Dir: t.TempDir(), DNS: []string{"dns.example"}})
	assert.Error(t, err)
}

func TestBrowseAndThePlaceInTheList(t *testing.T) {
	dir := withSongs(t)
	s := open(t, session.Options{Dir: dir})

	place, err := s.Place(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.ModeSongs, place.Request.Mode)
	assert.NotZero(t, place.Request.LanType, "the list opens on one language")
	all, err := s.Browse(t.Context(), flows.BrowseRequest{})
	require.NoError(t, err)
	assert.Equal(t, 40, all.Total)

	request := flows.BrowseRequest{Mode: flows.ModeSongs, Text: "COFFEE"}
	found, err := s.Browse(t.Context(), request)
	require.NoError(t, err)
	require.Len(t, found.Songs, 1)
	require.NoError(t, s.KeepPlace(t.Context(), request, 7))
	require.NoError(t, s.KeepPlace(t.Context(), flows.BrowseRequest{Mode: flows.ModeFavorites, Text: "party"}, 3))
	require.NoError(t, s.Close())

	s = open(t, session.Options{Dir: dir})
	place, err = s.Place(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.ModeFavorites, place.Request.Mode)
	assert.Equal(t, "party", place.Request.Text)
	assert.Equal(t, 3, place.Row)
	assert.Equal(t, "COFFEE", place.SongText, "each list keeps its search")
	assert.Zero(t, place.Request.LanType, "every language was a choice")
}

func TestQueueASongInTheDemo(t *testing.T) {
	s := open(t, session.Options{})
	require.NoError(t, s.KeepPlace(t.Context(), flows.BrowseRequest{Mode: flows.ModeArtists}, 0))
	require.NoError(t, s.StartDemo(t.Context()))

	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindQueue && u.Queue.Total > 0 })
	assert.Equal(t, 2, u.Queue.Total)
	place, err := s.Place(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.ModeSongs, place.Request.Mode, "the demo has a place of its own")

	done, err := s.SongAction(t.Context(), "reserve", "90003")
	require.NoError(t, err)
	assert.Equal(t, flows.ToneGood, done.Said.Tone)
	u = until(t, s, func(u session.Update) bool { return u.Kind == session.KindQueue && u.Queue.Total == 3 })
	assert.Equal(t, "90003", u.Queue.Entries[2].SongID)
	queue, err := s.EntryAction(t.Context(), "remove", u.Queue.Entries[2].EntryID)
	require.NoError(t, err)
	assert.Equal(t, 2, queue.Total)
	assert.Equal(t, "https://www.youtube.com/results?search_query=Copper+Lake+-+Harbor",
		s.YouTubeLink("Copper Lake", "Harbor"))

	now, err := s.Nudge(t.Context(), "key", 1, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, now.Key)
	now, err = s.Control(t.Context(), "volume", 100, 0)
	require.NoError(t, err)
	assert.Equal(t, 100, now.Volume)

	filed, err := s.CreateFolder(t.Context(), "Only in the demo", 90003)
	require.NoError(t, err)
	require.NotNil(t, filed.Picker)
	require.NoError(t, s.StopDemo(t.Context()))
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindQueue && u.Queue.Total == 0 })
	app, err := s.App(t.Context())
	require.NoError(t, err)
	assert.False(t, app.Demo)
	folders, err := s.Browse(t.Context(), flows.BrowseRequest{Mode: flows.ModeFavorites})
	require.NoError(t, err)
	for _, f := range folders.Folders {
		assert.NotEqual(t, "Only in the demo", f.Name)
	}
	place, err = s.Place(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.ModeArtists, place.Request.Mode, "the place from before the demo")
}

func online(u session.Update) bool {
	return u.Kind == session.KindConnection && u.Connection.Online
}

func TestLosingTheConnection(t *testing.T) {
	unit := fakeunit.Start(t)
	s := open(t, session.Options{Dir: withSongs(t), Resolve: at(unit)})
	until(t, s, online)
	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindNow && u.Now.HasSong })
	assert.Equal(t, fakeunit.Song, u.Now.Title)

	unit.Stop()
	var notice *flows.Said
	until(t, s, func(u session.Update) bool {
		if u.Kind == session.KindNotice {
			notice = u.Notice
		}
		return u.Kind == session.KindConnection && !u.Connection.Online
	})
	if notice == nil || notice.Tone == flows.ToneGood {
		notice = until(t, s, func(u session.Update) bool { return u.Kind == session.KindNotice }).Notice
	}
	assert.Equal(t, flows.ToneWarn, notice.Tone)
	_, err := s.Control(t.Context(), "pause", 0, 0)
	assert.Equal(t, flows.CodeOffline, codeOf(t, err))
}

// Suspend returns once the unit has been told, so that the phone can freeze the
// app and the unit keeps no place for it.
func TestSuspendAndResume(t *testing.T) {
	unit := fakeunit.Start(t)
	s := open(t, session.Options{Dir: withSongs(t), Resolve: at(unit)})
	until(t, s, online)
	require.Eventually(t, func() bool { return unit.Sessions() == 1 }, wait, tick)
	drain(t, s)

	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	s.Suspend()
	require.NoError(t, s.WaitSuspended(ctx))
	require.Eventually(t, func() bool { return unit.Sessions() == 0 }, time.Second, tick)
	connection, err := s.Connection(t.Context())
	require.NoError(t, err)
	assert.False(t, connection.Online)
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 1, unit.Opened())

	s.Resume()
	for {
		u := until(t, s, func(u session.Update) bool { return online(u) || u.Kind == session.KindNotice })
		require.NotEqual(t, session.KindNotice, u.Kind, "leaving and coming back is no news")
		if online(u) {
			break
		}
	}
	require.Eventually(t, func() bool { return unit.Opened() == 2 }, wait, tick)
}

func TestCloseTellsTheUnit(t *testing.T) {
	unit := fakeunit.Start(t)
	s := open(t, session.Options{Dir: withSongs(t), Resolve: at(unit)})
	until(t, s, online)
	require.Eventually(t, func() bool { return unit.Sessions() == 1 }, wait, tick)

	waiting := make(chan error, 1)
	go func() {
		for {
			if _, err := s.Next(context.Background()); err != nil {
				waiting <- err
				return
			}
		}
	}()
	require.NoError(t, s.Close())
	require.Eventually(t, func() bool { return unit.Sessions() == 0 }, time.Second, tick)
	assert.Equal(t, flows.CodeClosed, codeOf(t, <-waiting))
	_, err := s.Now(t.Context())
	assert.Equal(t, flows.CodeClosed, codeOf(t, err))
	assert.NoError(t, s.Close(), "twice is as good as once")
}

// An app that reads no updates for a while gets the present, and each kind once.
func TestOnlyTheNewestOfEachKindWaits(t *testing.T) {
	unit := fakeunit.Start(t)
	s := open(t, session.Options{Dir: withSongs(t), Resolve: at(unit)})
	until(t, s, online)
	drainable := func() map[session.Kind]int {
		count := map[session.Kind]int{}
		for range 8 {
			ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
			u, err := s.Next(ctx)
			cancel()
			if err != nil {
				break
			}
			count[u.Kind]++
		}
		return count
	}
	// The unit tells its state twenty times a second.
	time.Sleep(time.Second)
	for range 5 {
		s.ShowActions(true)
		s.ShowActions(false)
	}
	s.ShowActions(true)
	count := drainable()
	assert.LessOrEqual(t, count[session.KindNow], 2)
	assert.Equal(t, 1, count[session.KindPreferences])

	// A state that is the same again is not told.
	unit.Stop()
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection && !u.Connection.Online })
	drain(t, s)
	s.ShowActions(true)
	assert.NotContains(t, drain(t, s), session.KindPreferences)
	s.TellAll()
	assert.Contains(t, drain(t, s), session.KindPreferences)
}

func TestTheSongListArrivesWithProgress(t *testing.T) {
	unit := fakeunit.Start(t)
	halfway := make(chan struct{})
	s := open(t, session.Options{Resolve: at(unit),
		Fetch: func(ctx context.Context, path string, progress func(have, total int)) error {
			progress(50, 100)
			<-halfway
			return catalog.Create(path, "FIXTURE", demo.Songs())
		}})
	u := until(t, s, func(u session.Update) bool {
		return u.Kind == session.KindSongList && u.SongList.Percent == 50
	})
	assert.True(t, u.SongList.Downloading)
	assert.Equal(t, "Downloading the song list from the karaoke device…", u.SongList.Text)
	close(halfway)
	u = until(t, s, func(u session.Update) bool { return u.Kind == session.KindSongList && u.SongList.Ready })
	assert.Equal(t, 40, u.SongList.Songs)
	assert.False(t, u.SongList.Downloading || u.SongList.CanImport)
	assert.Empty(t, u.SongList.Text)

	path, err := s.SongListFile(t.Context())
	require.NoError(t, err)
	other := open(t, session.Options{})
	_, err = other.ImportSongs(t.Context(), filepath.Join(t.TempDir(), "none"))
	assert.Equal(t, flows.CodeNoFile, codeOf(t, err))
	list, err := other.ImportSongs(t.Context(), path)
	require.NoError(t, err)
	assert.Equal(t, 40, list.Songs)
}

func TestClosingDuringADownload(t *testing.T) {
	unit := fakeunit.Start(t)
	started, ended := make(chan struct{}), atomic.Bool{}
	dir := t.TempDir()
	s := open(t, session.Options{Dir: dir, Resolve: at(unit),
		Fetch: func(ctx context.Context, _ string, _ func(have, total int)) error {
			close(started)
			<-ctx.Done()
			time.Sleep(20 * time.Millisecond)
			ended.Store(true)
			return ctx.Err()
		}})
	select {
	case <-started:
	case <-time.After(wait):
		t.Fatal("the download did not start")
	}
	require.NoError(t, s.Close())
	assert.True(t, ended.Load(), "Close waits for the download")
	assert.NoFileExists(t, filepath.Join(dir, "song.db"))
}

func TestAnAddressTypedByHand(t *testing.T) {
	unit := fakeunit.Start(t)
	dir := withSongs(t)
	s := open(t, session.Options{Dir: dir})
	for _, bad := range []string{"two words", "host:port", "host:0", "http://host", "/"} {
		assert.Equal(t, flows.CodeBadAddress, codeOf(t, s.Connect(t.Context(), bad)), bad)
	}
	assert.Empty(t, s.Preferences().Address)
	require.NoError(t, s.Connect(t.Context(), " "+unit.Addr+" "))
	until(t, s, online)
	assert.Equal(t, unit.Addr, s.Preferences().Address)
	require.NoError(t, s.Close())

	s = open(t, session.Options{Dir: dir})
	until(t, s, online)
	require.NoError(t, s.Connect(t.Context(), ""))
	assert.Empty(t, s.Preferences().Address)
}

// A screen that shows where the app looks follows each address.
func TestTheAddressIsToldWhereNothingAnswers(t *testing.T) {
	s := open(t, session.Options{})
	for _, addr := range []string{"127.0.0.1:9", "127.0.0.1:10"} {
		require.NoError(t, s.Connect(t.Context(), addr))
		u := until(t, s, func(u session.Update) bool {
			return u.Kind == session.KindConnection && u.Connection.Address == addr
		})
		assert.False(t, u.Connection.Online)
	}
}

func TestTheDemoHasASongListOfItsOwn(t *testing.T) {
	s := open(t, session.Options{})
	list, err := s.SongList(t.Context())
	require.NoError(t, err)
	assert.False(t, list.Ready || list.Demo)
	assert.Contains(t, list.Text, "comes from the karaoke device")
	require.NoError(t, s.StartDemo(t.Context()))
	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindSongList && u.SongList.Demo })
	assert.True(t, u.SongList.Ready)
	require.NoError(t, s.StopDemo(t.Context()))
	until(t, s, func(u session.Update) bool {
		return u.Kind == session.KindSongList && !u.SongList.Demo && !u.SongList.Ready
	})
}

func TestPreferences(t *testing.T) {
	dir := t.TempDir()
	s := open(t, session.Options{Dir: dir, Languages: []string{"en-US"}})
	s.ShowActions(true)
	assert.True(t, s.Preferences().ShowActions)
	assert.Error(t, s.SetLanguage("xx"))
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection })
	require.NoError(t, s.SetLanguage("pt-BR"))
	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection })
	assert.Equal(t, i18n.Portuguese.T("Disconnected"), u.Connection.Title)
	require.NoError(t, s.Close())

	s = open(t, session.Options{Dir: dir, Languages: []string{"en-US"}})
	p := s.Preferences()
	assert.Equal(t, "pt-BR", p.Language)
	assert.False(t, p.ShowActions, "hidden at each start")
	assert.Equal(t, []session.Language{{Tag: "en", Name: "English"}, {Tag: "pt-BR", Name: "Português"}}, p.Languages)
	require.NoError(t, s.SetLanguage(""))
	assert.Equal(t, "en", s.Preferences().Speaks)
	require.NoError(t, s.Close())

	require.NoError(t, os.WriteFile(filepath.Join(dir, session.PreferencesFile), []byte("{"), 0o600))
	s = open(t, session.Options{Dir: dir, Languages: []string{"en-US"}})
	assert.Empty(t, s.Preferences().Language)
	assert.FileExists(t, filepath.Join(dir, session.DamagedPreferencesFile))
}

func TestFavoritesGoFromOneAppToAnother(t *testing.T) {
	from, to := open(t, session.Options{Dir: withSongs(t)}), open(t, session.Options{Dir: withSongs(t)})
	made, err := from.CreateFolder(t.Context(), "Party", 0)
	require.NoError(t, err)
	assert.Nil(t, made.Picker)
	filed, err := from.ToggleFavorite(t.Context(), made.Folder.ID, 90001)
	require.NoError(t, err)
	assert.True(t, filed.Picker.Favorite)
	_, err = from.FolderCode(t.Context(), 9999)
	assert.Equal(t, flows.CodeNoFolder, codeOf(t, err))

	sent, err := from.SendFolder(t.Context(), made.Folder.ID)
	require.NoError(t, err)
	require.NoError(t, to.StartDemo(t.Context()))
	got, err := to.Receive(t.Context(), sent)
	require.NoError(t, err)
	require.NotNil(t, got.Folder)
	assert.Equal(t, 1, got.Folder.Songs)
	app, err := to.App(t.Context())
	require.NoError(t, err)
	assert.False(t, app.Demo, "the songs are for the real favorites")
	merged, err := to.MergeCode(t.Context(), got.Folder.Code, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, merged.Added)

	backup, err := from.SendBackup(t.Context())
	require.NoError(t, err)
	got, err = to.Receive(t.Context(), backup)
	require.NoError(t, err)
	require.NotNil(t, got.Backup)
	restored, err := to.RestoreBackup(t.Context(), backup.Data)
	require.NoError(t, err)
	assert.Zero(t, restored.Added, "the song is there already")
	_, err = to.Receive(t.Context(), flows.Transfer{})
	assert.Equal(t, flows.CodeNothingIncoming, codeOf(t, err))
}

func TestAnUpdateIsPlainJSON(t *testing.T) {
	s := open(t, session.Options{Dir: withSongs(t)})
	require.NoError(t, s.StartDemo(t.Context()))
	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindNow && u.Now.HasSong })
	raw, err := json.Marshal(u)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Len(t, fields, 2)
	assert.Equal(t, "now", fields["kind"])
}

// The guest app asks a queue manager, which brings the song list and says what
// the app may do.
func TestTheQueueApp(t *testing.T) {
	served := filepath.Join(withSongs(t), "song.db")
	manager := kmapitest.New(t, kmapi.Request, served)
	s := open(t, session.Options{Backend: session.BackendQueue, Address: manager.URL})

	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindApp })
	assert.Equal(t, "CK Queue Remote", u.App.Name)
	assert.False(t, u.App.OffersDemo)
	assert.True(t, u.App.HasAccess)
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindSongList && u.SongList.Ready })
	mine, err := s.MySongs(t.Context())
	require.NoError(t, err)
	assert.Nil(t, mine.Problem)
	assert.True(t, mine.Accepting)
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, s.StartDemo(t.Context())))

	_, err = s.SongAction(t.Context(), "reserve", "1001")
	assert.Equal(t, flows.CodeNeedsCode, codeOf(t, err))
	said, err := s.NameSinger(t.Context(), "Ana")
	require.NoError(t, err)
	assert.Equal(t, "Hello, Ana", said.Text)
	_, err = s.SongAction(t.Context(), "request", "1001")
	require.NoError(t, err)
	u = until(t, s, func(u session.Update) bool {
		return u.Kind == session.KindMySongs && len(u.MySongs.Requests) == 1
	})
	assert.Equal(t, "Ana", u.MySongs.Name)
	require.NoError(t, s.Withdraw(t.Context(), u.MySongs.Requests[0].ID))

	_, err = s.EnterCode(t.Context(), "9999")
	assert.Error(t, err)
	_, err = s.EnterCode(t.Context(), kmapitest.HostCode)
	require.NoError(t, err)
	// The two arrive in either order.
	host, evening := false, false
	until(t, s, func(u session.Update) bool {
		host = host || u.Kind == session.KindApp && u.App.HasHost
		evening = evening || u.Kind == session.KindEvening
		return host && evening
	})
	require.NoError(t, s.HostAction(t.Context(), "close", "", ""))
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindEvening && !u.Evening.Accepting })

	require.NoError(t, s.ForgetCode(t.Context()))
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindApp && !u.App.HasHost })

	for _, bad := range []string{"ftp://host", "http://", "two words"} {
		assert.Equal(t, flows.CodeBadAddress, codeOf(t, s.Connect(t.Context(), bad)), bad)
	}
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	s.Suspend()
	require.NoError(t, s.WaitSuspended(ctx))
	s.Resume()
	require.Eventually(t, func() bool {
		c, err := s.Connection(t.Context())
		return err == nil && c.Online
	}, wait, tick)
}

// Steps, changes of machine and the end may come from several threads at once.
func TestManyThreadsAtOnce(t *testing.T) {
	unit := fakeunit.Start(t)
	s := open(t, session.Options{Dir: withSongs(t), Resolve: at(unit)})
	until(t, s, online)
	var work sync.WaitGroup
	stop := make(chan struct{})
	for _, fn := range []func(context.Context){
		func(ctx context.Context) { _, _ = s.Browse(ctx, flows.BrowseRequest{Text: "A"}) },
		func(ctx context.Context) { _, _ = s.Now(ctx) },
		func(ctx context.Context) { _, _ = s.Queue(ctx) },
		func(ctx context.Context) { _ = s.StartDemo(ctx); _ = s.StopDemo(ctx) },
		func(ctx context.Context) { _, _ = s.ToggleFavorite(ctx, 1, 90002) },
		func(ctx context.Context) { _ = s.SetLanguage("pt-BR"); _ = s.SetLanguage("") },
		func(ctx context.Context) { s.Suspend(); _ = s.WaitSuspended(ctx); s.Resume() },
		func(context.Context) { s.TellAll(); s.ScreenOpened() },
		func(ctx context.Context) { _, _ = s.Next(ctx) },
	} {
		work.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
				fn(ctx)
				cancel()
			}
		})
	}
	time.Sleep(700 * time.Millisecond)
	assert.NoError(t, s.Close())
	close(stop)
	work.Wait()
}
