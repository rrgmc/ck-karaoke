package updates

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RangelReale/personal-ai-shared/go/updatecheck"
)

// release serves the manifest of a version, and counts the requests.
type release struct {
	version atomic.Value
	hits    atomic.Int32
	url     string
}

func newRelease(t *testing.T, version string) *release {
	r := &release{}
	r.version.Store(version)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r.hits.Add(1)
		fmt.Fprintf(w, `{"schema":1,"version":%q,"url":"https://example.com/release"}`, r.version.Load())
	}))
	t.Cleanup(srv.Close)
	r.url = srv.URL
	return r
}

func checker(t *testing.T, file, url string) *Checker {
	t.Helper()
	return New(Options{App: Karaoke, File: file, URL: url, Version: "1.0.0",
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func TestAFoundVersionSurvivesARestart(t *testing.T) {
	r, file := newRelease(t, "1.1.0"), filepath.Join(t.TempDir(), "data", "updates.json")
	c := checker(t, file, r.url)
	require.Nil(t, c.Available())
	changes := 0
	c.OnChange(func() { changes++ })
	c.check(context.Background(), updatecheck.Automatic)
	require.NotNil(t, c.Available())
	assert.Equal(t, 1, changes)

	again := checker(t, file, r.url)
	require.NotNil(t, again.Available())
	assert.Equal(t, "1.1.0", again.Available().Version)
	assert.Equal(t, "https://example.com/release", Link(again.Available()))
	again.check(context.Background(), updatecheck.Automatic)
	assert.EqualValues(t, 1, r.hits.Load(), "one automatic check a day")

	updated := New(Options{App: Karaoke, File: file, URL: r.url, Version: "1.1.0"})
	assert.Nil(t, updated.Available(), "the app is that version now")
}

func TestSkipHidesOnlyThatVersion(t *testing.T) {
	r, file := newRelease(t, "1.1.0"), filepath.Join(t.TempDir(), "updates.json")
	c := checker(t, file, r.url)
	_, err := c.CheckNow(context.Background())
	require.NoError(t, err)
	c.Skip()
	assert.Nil(t, c.Available())

	tomorrow := func(c *Checker) { c.change(func(k *kept) { k.LastCheck = k.LastCheck.Add(-updatecheck.Throttle) }) }
	c = checker(t, file, r.url)
	tomorrow(c)
	c.check(context.Background(), updatecheck.Automatic)
	assert.Nil(t, c.Available())

	r.version.Store("1.2.0")
	tomorrow(c)
	c.check(context.Background(), updatecheck.Automatic)
	require.NotNil(t, c.Available())
	assert.Equal(t, "1.2.0", c.Available().Version)
}

func TestLaterHidesUntilTheNextCheck(t *testing.T) {
	r, file := newRelease(t, "1.1.0"), filepath.Join(t.TempDir(), "updates.json")
	c := checker(t, file, r.url)
	c.check(context.Background(), updatecheck.Automatic)
	c.Later()
	assert.Nil(t, checker(t, file, r.url).Available())
	c.change(func(k *kept) { k.LastCheck = k.LastCheck.Add(-updatecheck.Throttle) })
	c.check(context.Background(), updatecheck.Automatic)
	assert.NotNil(t, c.Available())
}

func TestTurnedOffOnlyTheUserChecks(t *testing.T) {
	r, file := newRelease(t, "1.1.0"), filepath.Join(t.TempDir(), "updates.json")
	checker(t, file, r.url).SetEnabled(false)
	c := checker(t, file, r.url)
	assert.False(t, c.Enabled())
	c.check(context.Background(), updatecheck.Automatic)
	assert.Zero(t, r.hits.Load())
	u, err := c.CheckNow(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, u)
}

func TestAFailedCheckKeepsWhatIsKnown(t *testing.T) {
	r, file := newRelease(t, "1.1.0"), filepath.Join(t.TempDir(), "updates.json")
	c := checker(t, file, r.url)
	_, err := c.CheckNow(context.Background())
	require.NoError(t, err)
	r.version.Store("not a version")
	_, err = c.CheckNow(context.Background())
	assert.Error(t, err)
	assert.NotNil(t, c.Available())
}

func TestADamagedStateFileStartsAgain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "updates.json")
	require.NoError(t, os.WriteFile(file, []byte("{"), 0o600))
	c := checker(t, file, "http://127.0.0.1:0")
	assert.True(t, c.Enabled())
	assert.Nil(t, c.Available())
}

// The release script and the apps have to agree on the manifests' names.
func TestTheReleaseWritesEveryManifest(t *testing.T) {
	script, err := os.ReadFile(filepath.Join("..", ".github", "update-manifests.sh"))
	require.NoError(t, err)
	var written []string
	for _, m := range regexp.MustCompile(`(?m)^manifest (\S+) `).FindAllStringSubmatch(string(script), -1) {
		written = append(written, m[1])
	}
	assert.ElementsMatch(t, []string{Karaoke.Manifest, QueueRemote.Manifest, QueueManager.Manifest}, written)
}
