package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/demo"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/internal/fakeunit"
	"github.com/rrgmc/ck-karaoke/session"
)

const (
	// wait is how long a test waits for what happens by itself, asking every tick.
	wait, tick = 10 * time.Second, 5 * time.Millisecond
	// panics is a step that only the tests have.
	panics = "panics"
)

func init() {
	steps[panics] = func(context.Context, *session.Session, []byte) (any, error) { panic("a fault in a step") }
}

// reply is an answer whose value is not read yet.
type reply struct {
	Value json.RawMessage
	Error *flows.Error
}

func parse(t *testing.T, answer string) reply {
	t.Helper()
	var r reply
	require.NoError(t, json.Unmarshal([]byte(answer), &r), answer)
	return r
}

// value reads the value of an answer that has no error.
func value[T any](t *testing.T, answer string) T {
	t.Helper()
	r := parse(t, answer)
	require.Nil(t, r.Error, answer)
	var v T
	if r.Value != nil {
		require.NoError(t, json.Unmarshal(r.Value, &v), answer)
	}
	return v
}

func code(t *testing.T, answer string) flows.Code {
	t.Helper()
	r := parse(t, answer)
	require.NotNil(t, r.Error, answer)
	assert.NotEmpty(t, r.Error.Said)
	return r.Error.Code
}

// nowhere is an address of this computer where nothing answers. With one, no
// session searches the network.
func nowhere(t *testing.T) string {
	t.Helper()
	l, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { assert.NoError(t, l.Close()) }()
	return l.LocalAddr().String()
}

// start opens a session that ends with the test.
func start(t *testing.T, opts session.Options) int64 {
	t.Helper()
	if opts.Dir == "" {
		opts.Dir = t.TempDir()
	}
	if opts.Address == "" {
		opts.Address = nowhere(t)
	}
	b, err := json.Marshal(opts)
	require.NoError(t, err)
	number := value[opened](t, openSession(string(b))).Session
	t.Cleanup(func() { value[any](t, closeSession(number)) })
	return number
}

func withSongs(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, catalog.Create(filepath.Join(dir, "song.db"), "FIXTURE", demo.Songs()))
	return dir
}

// until reads updates until one satisfies want. Updates of different kinds come
// in no fixed order.
func until(t *testing.T, number int64, want func(session.Update) bool) session.Update {
	t.Helper()
	late := time.AfterFunc(wait, func() { callStep(number, stopWaiting, "") })
	defer late.Stop()
	for {
		if u := value[session.Update](t, nextUpdate(number)); want(u) {
			return u
		}
	}
}

func online(u session.Update) bool { return u.Kind == session.KindConnection && u.Connection.Online }

func TestOpenWithoutAUnit(t *testing.T) {
	s := start(t, session.Options{Languages: []string{"pt-BR"}})
	u := until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection })
	assert.False(t, u.Connection.Online)
	assert.Equal(t, flows.CodeNoSongList, code(t, callStep(s, "browse", `{"request":{"mode":"songs"}}`)))
	assert.Equal(t, "pt-BR", value[session.Words](t, callStep(s, "words", "")).Language)
}

func TestBrowse(t *testing.T) {
	s := start(t, session.Options{Dir: withSongs(t)})
	first := value[flows.Browse](t, callStep(s, "browse", `{"request":{"mode":"songs","limit":5}}`))
	require.Len(t, first.Songs, 5)
	assert.True(t, first.HasMore)
	second := value[flows.Browse](t, callStep(s, "browse",
		fmt.Sprintf(`{"request":{"mode":"songs","limit":5,"offset":%d}}`, first.NextOffset)))
	require.NotEmpty(t, second.Songs)
	assert.NotEqual(t, first.Songs[0], second.Songs[0])
}

func TestQueueASongInTheDemo(t *testing.T) {
	s := start(t, session.Options{})
	value[any](t, callStep(s, "startDemo", "{}"))
	until(t, s, online)
	songs := value[flows.Browse](t, callStep(s, "browse", `{"request":{"mode":"songs"}}`)).Songs
	require.NotEmpty(t, songs)
	id := fmt.Sprint(songs[0].ID)
	done := value[flows.SongDone](t, callStep(s, "songAction", fmt.Sprintf(`{"action":"reserve","songID":%q}`, id)))
	assert.NotEmpty(t, done.Said)
	until(t, s, func(u session.Update) bool {
		return u.Kind == session.KindQueue && slices.ContainsFunc(u.Queue.Entries, func(e flows.QueuedSong) bool { return e.SongID == id })
	})
}

func TestLosingTheConnection(t *testing.T) {
	unit := fakeunit.Start(t)
	s := start(t, session.Options{Address: unit.Addr, Dir: withSongs(t)})
	until(t, s, online)
	unit.Stop()
	until(t, s, func(u session.Update) bool { return u.Kind == session.KindConnection && !u.Connection.Online })
	assert.Equal(t, flows.CodeOffline, code(t, callStep(s, "songAction", `{"action":"reserve","songID":"1"}`)))
}

func TestSuspendAndResume(t *testing.T) {
	unit := fakeunit.Start(t)
	s := start(t, session.Options{Address: unit.Addr, Dir: withSongs(t)})
	until(t, s, online)
	value[any](t, callStep(s, "suspend", ""))
	value[any](t, callStep(s, "waitSuspended", ""))
	require.Eventually(t, func() bool { return unit.Sessions() == 0 }, wait, tick)
	value[any](t, callStep(s, "resume", ""))
	// It may be online again before anybody asked, and a state that is equal to
	// the one told last is not told again.
	value[any](t, callStep(s, "tellAll", ""))
	until(t, s, online)
}

func TestCloseTellsTheUnitAndEndsTheWait(t *testing.T) {
	unit := fakeunit.Start(t)
	s := start(t, session.Options{Address: unit.Addr, Dir: withSongs(t)})
	until(t, s, online)

	waited := make(chan string)
	go func() {
		for {
			if answer := nextUpdate(s); strings.Contains(answer, `"error"`) {
				waited <- answer
				return
			}
		}
	}()
	var closing sync.WaitGroup
	for range 3 {
		closing.Go(func() { assert.Equal(t, "{}", closeSession(s)) })
	}
	closing.Wait()
	require.Eventually(t, func() bool { return unit.Sessions() == 0 }, wait, tick)
	select {
	case answer := <-waited:
		assert.Equal(t, flows.CodeClosed, code(t, answer))
	case <-time.After(wait):
		t.Fatal("closing did not end the wait")
	}

	assert.Equal(t, "{}", closeSession(s))
	assert.Equal(t, flows.CodeClosed, code(t, nextUpdate(s)))
	assert.Equal(t, flows.CodeClosed, code(t, callStep(s, "queue", "")))
	assert.Equal(t, flows.CodeClosed, code(t, callStep(s, stopWaiting, "")))
}

func TestStopWaiting(t *testing.T) {
	s := start(t, session.Options{})
	// Before the wait, and while it lasts.
	value[any](t, callStep(s, stopWaiting, ""))
	for range 2 {
		time.AfterFunc(50*time.Millisecond, func() { callStep(s, stopWaiting, "") })
		for {
			if r := parse(t, nextUpdate(s)); r.Error != nil {
				assert.Equal(t, flows.CodeCanceled, r.Error.Code)
				break
			}
		}
	}
}

func TestAPanicIsAnError(t *testing.T) {
	s := start(t, session.Options{})
	assert.Equal(t, flows.CodeInternal, code(t, callStep(s, panics, "")))
	assert.NotEmpty(t, value[session.Words](t, callStep(s, "words", "")).Language, "the session works as before")
}

func TestBadInput(t *testing.T) {
	assert.Equal(t, flows.CodeBadInput, code(t, openSession("{")))
	assert.Equal(t, flows.CodeBadInput, code(t, openSession(`{"folder":"x"}`)))
	assert.Equal(t, flows.CodeFailed, code(t, openSession("{}")), "no data folder")

	s := start(t, session.Options{})
	for _, values := range []string{"[", `{"request":1}`, `{"nothing":1}`, `{} {}`, `{}]`, `"text"`} {
		assert.Equal(t, flows.CodeBadInput, code(t, callStep(s, "browse", values)), values)
	}
	assert.Equal(t, flows.CodeUnknownStep, code(t, callStep(s, "close", "")))
	assert.Equal(t, flows.CodeUnknownStep, code(t, callStep(s, "", "")))
	assert.Equal(t, flows.CodeClosed, code(t, callStep(s+100, "queue", "")))
	assert.Equal(t, flows.CodeClosed, code(t, callStep(0, "queue", "")))
}

func TestWordsNeedNoSession(t *testing.T) {
	words := value[session.Words](t, callStep(0, "wordsFor", `{"languages":["pt-PT"]}`))
	assert.Equal(t, "pt-BR", words.Language)
	assert.NotEmpty(t, words.Words)
}

func TestEveryMethodIsAStep(t *testing.T) {
	methods := reflect.TypeFor[*session.Session]()
	want := []string{"Close", "Next", panics}
	for name := range steps {
		if name != panics {
			want = append(want, strings.ToUpper(name[:1])+name[1:])
		}
	}
	var got []string
	for i := range methods.NumMethod() {
		got = append(got, methods.Method(i).Name)
	}
	assert.ElementsMatch(t, append(got, panics), want, "run go run ./internal/cmd/gennative")
}

func TestManyThreadsAndSessionsAtOnce(t *testing.T) {
	var all sync.WaitGroup
	// One session of each app, because go-raknet must not dial twice at once.
	for _, backend := range []string{session.BackendUnit, session.BackendQueue} {
		s := start(t, session.Options{Dir: withSongs(t), Backend: backend})
		if backend == session.BackendUnit {
			value[any](t, callStep(s, "startDemo", ""))
			until(t, s, online)
		}
		for i := range 4 {
			all.Go(func() {
				for range 10 {
					value[flows.Browse](t, callStep(s, "browse", `{"request":{"mode":"songs"}}`))
					value[flows.QueueList](t, callStep(s, "queue", ""))
					callStep(s, "control", `{"action":"volume","amount":5,"mic":0}`)
					if i == 0 {
						callStep(s, "tellAll", "")
						nextUpdate(s)
					}
				}
			})
		}
	}
	all.Wait()
}

func TestTheLogHoldsNoAddress(t *testing.T) {
	var b strings.Builder
	line := func(l *slog.Logger) {
		l.Debug("song search", "text", "a private search")
		l.Info("device found", "addr", "192.0.2.7:19132", "count", 3)
		l.Warn("connection lost", "err", "dial udp [2001:db8::1%en0]:5: lookup unit.example: read 192.0.2.7:5", "addr", fmt.Errorf("192.0.2.9"))
	}
	line(slog.New(textLog(&b, false)))
	for _, secret := range []string{"192.0.2", "2001:db8", "unit.example", "private"} {
		assert.NotContains(t, b.String(), secret)
	}
	assert.Contains(t, b.String(), "level=WARN")
	assert.Contains(t, b.String(), "count=3")

	b.Reset()
	line(slog.New(textLog(&b, true)))
	assert.Contains(t, b.String(), "addr=192.0.2.7:19132")
}
