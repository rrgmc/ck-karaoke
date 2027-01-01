package webui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/updates"
)

// updatesServer is settingsServer with an update check on a manifest of
// version 9.0.0, whose downloads are assets, in JSON.
func updatesServer(t *testing.T, assets string) *Server {
	t.Helper()
	release := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"schema":1,"version":"9.0.0","url":"https://example.com/release","assets":%s}`, assets)
	}))
	t.Cleanup(release.Close)
	s, name := settingsServer(t)
	s.updates = updates.New(updates.Options{App: updates.Karaoke, Version: "1.0.0", URL: release.URL,
		File: filepath.Join(filepath.Dir(name), "updates.json"), Logger: s.logger})
	s.updates.OnChange(s.publishUpdate)
	return s
}

func get(s *Server, path string) string {
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Body.String()
}

func TestANewerVersionShowsOnEveryPage(t *testing.T) {
	os := runtime.GOOS
	if os == "darwin" {
		os = "macos"
	}
	s := updatesServer(t, `{"`+os+`":{"url":"https://example.com/file"}}`)
	assert.NotContains(t, get(s, "/"), "update-notice")

	stream, release := s.hub.subscribe(i18n.Portuguese)
	defer release()
	w := postSettings(s, "/updates/check", "")
	assert.Contains(t, w.Body.String(), "Version 9.0.0 is out.")
	u := <-stream
	assert.Equal(t, eventUpdate, u.event)
	assert.Contains(t, u.html, "Saiu o CK Karaoke 9.0.0.")

	for _, path := range []string{"/", "/now", "/queue", "/setup"} {
		page := get(s, path)
		assert.Contains(t, page, "CK Karaoke 9.0.0 is out.", path)
		assert.Contains(t, page, `href="https://example.com/file"`, path)
	}
}

func TestWithoutADownloadTheNoticeLinksTheReleasePage(t *testing.T) {
	s := updatesServer(t, `{}`)
	postSettings(s, "/updates/check", "")
	page := get(s, "/")
	assert.Contains(t, page, `href="https://example.com/release"`)
	assert.Contains(t, page, "Open the release page")
}

func TestTheNoticeIsAnswered(t *testing.T) {
	for _, answer := range []string{"later", "skip"} {
		t.Run(answer, func(t *testing.T) {
			s := updatesServer(t, `{}`)
			_, err := s.updates.CheckNow(context.Background())
			require.NoError(t, err)
			w := postSettings(s, "/updates/"+answer, "")
			assert.Equal(t, http.StatusOK, w.Code)
			assert.NotContains(t, w.Body.String(), "update-notice")
			assert.NotContains(t, get(s, "/"), "update-notice")
		})
	}
}

func TestSettingsTurnTheDailyCheckOff(t *testing.T) {
	s := updatesServer(t, `{}`)
	assert.Contains(t, get(s, "/setup"), "This is version 1.0.0.")
	postSettings(s, "/updates/enabled", "")
	assert.False(t, s.updates.Enabled())
	postSettings(s, "/updates/enabled", "enabled=1")
	assert.True(t, s.updates.Enabled())
}

func TestACopyThatDoesNotCheckSaysNothing(t *testing.T) {
	s, _ := settingsServer(t)
	assert.NotContains(t, get(s, "/setup"), "New versions")
	assert.Equal(t, http.StatusNotFound, postSettings(s, "/updates/check", "").Code)
}
