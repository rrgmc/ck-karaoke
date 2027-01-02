package flows_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/demo"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/protocol"
	"github.com/rrgmc/ck-karaoke/updates"
)

// writeSongs is a fetcher that writes the demo's song list.
func writeSongs(_ context.Context, path string, progress func(have, total int)) error {
	for have := range 1001 {
		progress(have, 1000)
	}
	return catalog.Create(path, "DEMO", demo.Songs())
}

func TestASongListArrivesByDownload(t *testing.T) {
	var changes atomic.Int32
	l := &flows.SongList{Path: filepath.Join(t.TempDir(), "song.db"), Fetcher: writeSongs,
		Changed: func() { changes.Add(1) }}
	assert.Nil(t, l.Load())
	l.Fetch()
	require.Eventually(t, func() bool { return l.State().Ready }, 5*time.Second, time.Millisecond)
	assert.Equal(t, 40, l.Load().Info().Songs)
	// The start, each percent and the end, not every byte.
	assert.LessOrEqual(t, changes.Load(), int32(110))

	before := l.Load()
	l.Fetch()
	assert.Same(t, before, l.Load(), "a list in place is never replaced")
	assert.ErrorIs(t, l.Import(strings.NewReader("")), flows.ErrUnsupported)
	l.Close()
}

func TestAFailedDownloadCanBeTriedAgain(t *testing.T) {
	var broken atomic.Bool
	broken.Store(true)
	l := &flows.SongList{Path: filepath.Join(t.TempDir(), "song.db"),
		Fetcher: func(ctx context.Context, path string, progress func(int, int)) error {
			if broken.Load() {
				return errors.New("gone")
			}
			return writeSongs(ctx, path, progress)
		}}
	defer l.Close()
	l.Fetch()
	require.Eventually(t, func() bool { return l.State().Err != nil }, 5*time.Second, time.Millisecond)
	assert.ErrorIs(t, l.State().Err, flows.ErrSongListDownload)
	broken.Store(false)
	l.Fetch()
	require.Eventually(t, func() bool { return l.Load() != nil }, 5*time.Second, time.Millisecond)
}

// Close ends a download under way and waits for it.
func TestClosingDuringADownload(t *testing.T) {
	started := make(chan struct{})
	var ended atomic.Bool
	l := &flows.SongList{Path: filepath.Join(t.TempDir(), "song.db"),
		Fetcher: func(ctx context.Context, _ string, _ func(int, int)) error {
			close(started)
			<-ctx.Done()
			time.Sleep(20 * time.Millisecond)
			ended.Store(true)
			return ctx.Err()
		}}
	l.Fetch()
	<-started
	l.Close()
	assert.True(t, ended.Load())
	assert.Nil(t, l.Load())
	l.Fetch()
	assert.ErrorIs(t, l.Import(strings.NewReader("")), flows.ErrUnsupported)
}

func TestImportRefusesAnythingButASongList(t *testing.T) {
	dir := t.TempDir()
	l := &flows.SongList{Path: filepath.Join(dir, "song.db")}
	defer l.Close()
	assert.ErrorIs(t, l.ImportFile(filepath.Join(dir, "none")), flows.ErrNoFile)
	other := filepath.Join(dir, "other.txt")
	require.NoError(t, os.WriteFile(other, []byte("not a song list"), 0o644))
	assert.ErrorIs(t, l.ImportFile(other), flows.ErrNotSongList)
	assert.NoFileExists(t, l.Path)
}

func TestSettingsOfTheDemo(t *testing.T) {
	f, _ := steps(t)
	s := f.Settings()
	assert.False(t, s.HasMachine)
	assert.False(t, s.HasName)
	assert.Equal(t, "40 songs", s.SongsText)
	assert.False(t, s.SavesSongs, "nobody needs the demo's list")
	assert.Nil(t, s.Updates)
	_, err := f.SongListFile()
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))
	f.Songs = nil
	_, err = f.SongListFile()
	assert.Equal(t, flows.CodeNoSongList, codeOf(t, err))
}

func TestTheSessionNameIsKept(t *testing.T) {
	f, _ := steps(t)
	dev := flows.NewDevice("", protocol.Identity{Name: "Phone"}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	f.Backend = flows.NewUnit(dev)
	_, _, err := f.SaveName("Kitchen")
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))

	f.NameFile = filepath.Join(t.TempDir(), "sub", "name.txt")
	s := f.Settings()
	assert.Equal(t, "Phone", s.Name)
	assert.Equal(t, "Not found yet. The app keeps looking on this network.", s.Machine)
	_, _, err = f.SaveName("  ")
	assert.Equal(t, flows.CodeNameEmpty, codeOf(t, err))
	name, said, err := f.SaveName(" Kitchen ")
	require.NoError(t, err)
	assert.Equal(t, "Kitchen", name)
	assert.Equal(t, flows.ToneGood, said.Tone)
	assert.Equal(t, "Kitchen", flows.ReadName(f.NameFile))
	assert.Equal(t, "Kitchen", dev.Identity().Name)
}

// managed is a machine behind a queue manager.
type managed struct {
	*demo.Machine
	info flows.SetupInfo
	me   flows.Me
	host flows.HostView
	err  error
	did  []string
}

func (m *managed) SetupInfo(context.Context) flows.SetupInfo { return m.info }
func (m *managed) EnterCode(_ context.Context, code string) error {
	m.did = append(m.did, "code "+code)
	return m.err
}
func (m *managed) ForgetCode() error { return m.err }

func TestTheAccessAtAQueueManager(t *testing.T) {
	f, m := steps(t)
	_, err := f.Access(t.Context())
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))
	_, err = f.EnterCode(t.Context(), "1234")
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))

	q := &managed{Machine: m, info: flows.SetupInfo{Name: "Bar", Addr: "192.0.2.1:8177", Level: "host", Room: "view"}}
	f.Backend = q
	a, err := f.Access(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "run the evening", a.LevelText)
	assert.Equal(t, "see the queue", a.RoomText)
	assert.Nil(t, a.Problem)

	_, err = f.EnterCode(t.Context(), " ")
	assert.Equal(t, flows.CodeCodeEmpty, codeOf(t, err))
	said, err := f.EnterCode(t.Context(), " 1234 ")
	require.NoError(t, err)
	assert.Equal(t, "Code accepted", said.Text)
	assert.Equal(t, []string{"code 1234"}, q.did)
	assert.NoError(t, f.ForgetCode())

	q.err, q.info.Err = flows.ErrWrongCode, flows.ErrQueueManager
	_, err = f.EnterCode(t.Context(), "1")
	assert.Equal(t, flows.CodeWrongCode, codeOf(t, err))
	a, err = f.Access(t.Context())
	require.NoError(t, err)
	assert.Equal(t, flows.CodeQueueManager, a.Problem.Code)
}

func TestTheCheckForANewerVersion(t *testing.T) {
	f, _ := steps(t)
	_, err := f.CheckForUpdate(t.Context())
	assert.Equal(t, flows.CodeUnsupported, codeOf(t, err))
	assert.Empty(t, f.UpdateNotice().Version)

	release := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"schema":1,"version":"9.0.0","url":"https://example.com/release","assets":{}}`)
	}))
	defer release.Close()
	f.AppName = "CK Karaoke"
	f.Updates = updates.New(updates.Options{App: updates.Karaoke, Version: "1.0.0", URL: release.URL,
		File: filepath.Join(t.TempDir(), "updates.json")})

	got, err := f.CheckForUpdate(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Version 9.0.0 is out.", got.Said)
	n := f.UpdateNotice()
	assert.Equal(t, flows.UpdateNotice{App: "CK Karaoke", Version: "9.0.0", Said: "CK Karaoke 9.0.0 is out.",
		Link: "https://example.com/release", Notes: "https://example.com/release"}, n)
	require.NoError(t, f.HideUpdate(true))
	assert.Empty(t, f.UpdateNotice().Version)

	got, err = f.EnableUpdates(false)
	require.NoError(t, err)
	assert.False(t, got.Enabled)

	release.Close()
	got, err = f.CheckForUpdate(t.Context())
	require.NoError(t, err)
	assert.True(t, got.Failed)
	assert.Contains(t, got.Said, "needs an internet connection")
}

func TestPrivacyAndYouTubeLinks(t *testing.T) {
	assert.True(t, strings.HasSuffix(flows.PrivacyURL(i18n.Portuguese), "PRIVACY.pt-BR.md"))
	assert.True(t, strings.HasSuffix(flows.PrivacyURL(i18n.English), "PRIVACY.md"))
	assert.Equal(t, flows.YouTubeResults+"A+-+B", flows.YouTubeURL("A", "B"))
	assert.Equal(t, flows.YouTubeResults+"B", flows.YouTubeURL("", " B "))
}
