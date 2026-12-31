package server

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// demoRun starts a server with no machine and no song list, as on a first
// launch, and returns a browser for it.
func demoRun(t *testing.T) (base, dir string, browser *http.Client) {
	t.Helper()
	dir = t.TempDir()
	listen, _ := runUntilReady(t, Config{
		SongDB:  filepath.Join(dir, "song.db"),
		FavDB:   filepath.Join(dir, "favorites.db"),
		Resolve: blockingSearch(make(chan struct{}, 1)),
	})
	return "http://" + listen, dir, newBrowser(t)
}

func newBrowser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	// Its own connections, closed before the server stops: a spare one that was
	// never used holds the shutdown up for five seconds.
	transport := &http.Transport{}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Jar: jar, Transport: transport}
}

func body(t *testing.T, resp *http.Response, err error) string {
	t.Helper()
	require.NoError(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(b))
	return string(b)
}

func get(t *testing.T, c *http.Client, url string) string {
	t.Helper()
	resp, err := c.Get(url)
	return body(t, resp, err)
}

func post(t *testing.T, c *http.Client, url string, form url.Values) string {
	t.Helper()
	resp, err := c.PostForm(url, form)
	return body(t, resp, err)
}

func TestTheDemoWorksWithoutAMachine(t *testing.T) {
	base, dir, browser := demoRun(t)
	first := get(t, browser, base+"/")
	assert.Contains(t, first, `action="/demo/start"`)
	assert.Contains(t, get(t, browser, base+"/setup"), `action="/demo/start"`)

	songs := post(t, browser, base+"/demo/start", nil)
	assert.Contains(t, songs, `action="/demo/stop"`, "every demo page says that it is one")
	assert.Contains(t, songs, "ANCHORS IN MY COFFEE")
	assert.NotContains(t, songs, "youtube.com", "nobody recorded the demo's songs")
	assert.NotContains(t, songs, "ALMOFADA", "the list opens on English, as the real one does")
	assert.Contains(t, get(t, browser, base+"/?lan=2"), "ALMOFADA")
	assert.Contains(t, get(t, browser, base+"/?mode=artists&lan=0"), "Dona Berinjela")

	post(t, browser, base+"/song/90003/reserve", nil)
	assert.Contains(t, get(t, browser, base+"/queue"), "THE BISCUIT TIDE")
	assert.Contains(t, get(t, browser, base+"/now"), "Captain Teaspoon")

	settings := get(t, browser, base+"/setup")
	assert.NotContains(t, settings, "/songlist/song.db", "the invented list must not reach a real app")
	assert.NotContains(t, settings, `action="/demo/start"`)
	resp, err := browser.Get(base + "/songlist/song.db")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	assert.Contains(t, post(t, browser, base+"/demo/stop", nil), `action="/demo/start"`)
	assert.NoFileExists(t, filepath.Join(dir, "song.db"), "the demo must not leave a real song list")
}

func TestTheDemoIsOnlyForTheBrowserThatOpenedIt(t *testing.T) {
	base, _, browser := demoRun(t)
	post(t, browser, base+"/demo/start", nil)
	assert.NotContains(t, get(t, newBrowser(t), base+"/"), "ANCHORS IN MY COFFEE")

	// A cookie from an earlier run does not open it either.
	r, err := http.NewRequest("GET", base+"/", nil)
	require.NoError(t, err)
	r.AddCookie(&http.Cookie{Name: demoCookie, Value: "earlier"})
	resp, err := newBrowser(t).Do(r)
	assert.NotContains(t, body(t, resp, err), "ANCHORS IN MY COFFEE")
}

func TestTheDemoKeepsItsFavoritesApart(t *testing.T) {
	base, _, browser := demoRun(t)
	// As the page itself asks, through htmx.
	htmx := func(method, path string) string {
		r, err := http.NewRequest(method, base+path, nil)
		require.NoError(t, err)
		r.Header.Set("HX-Request", "true")
		resp, err := browser.Do(r)
		return body(t, resp, err)
	}
	// The folder picker of any song lists every folder.
	folders := func() string { return htmx("GET", "/favorites/sheet/90001") }

	htmx("POST", "/favorites/folders?song=90001&name=Real+folder")
	require.Contains(t, folders(), "Real folder")

	post(t, browser, base+"/demo/start", nil)
	htmx("POST", "/favorites/folders?song=90001&name=Demo+folder")
	assert.Contains(t, folders(), "Demo folder")
	assert.NotContains(t, folders(), "Real folder")

	post(t, browser, base+"/demo/stop", nil)
	assert.Contains(t, folders(), "Real folder")
	assert.NotContains(t, folders(), "Demo folder")
}

// Favorites sent from the other app go to the real ones, even from the demo.
func TestIncomingFavoritesLeaveTheDemo(t *testing.T) {
	base, _, browser := demoRun(t)
	post(t, browser, base+"/demo/start", nil)
	resp, err := browser.Get(base + "/favorites/backup/incoming")
	require.NoError(t, err)
	resp.Body.Close()
	assert.NotContains(t, get(t, browser, base+"/"), "ANCHORS IN MY COFFEE")
}

// The demo's files from an earlier run are replaced, not added to.
func TestTheDemoStartsAfresh(t *testing.T) {
	base, dir, browser := demoRun(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "demo"), 0o755))
	for _, name := range []string{"song.db", "favorites.db"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "demo", name), []byte("old"), 0o600))
	}
	assert.Equal(t, 1, strings.Count(post(t, browser, base+"/demo/start", nil), "ANCHORS IN MY COFFEE"))
}
