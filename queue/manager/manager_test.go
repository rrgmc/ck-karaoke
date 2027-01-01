package manager

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/queue/fair"
	"github.com/rrgmc/ck-karaoke/queue/kmapi"
	"github.com/rrgmc/ck-karaoke/updates"
)

func TestSettingsValidate(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Settings)
		err    string
	}{
		{"the defaults", func(*Settings) {}, ""},
		{"turns", func(s *Settings) { s.Order = fair.Turns }, ""},
		{"an unknown order", func(s *Settings) { s.Order = "random" }, "order must be"},
		{"host is never a room level", func(s *Settings) { s.Room = "host" }, "room level"},
		{"a short code", func(s *Settings) { s.QueueCode = "123" }, "at least 4"},
		{"two equal codes", func(s *Settings) { s.QueueCode, s.HostCode = "1234", "1234" }, "are the same"},
		{"an unknown foreign policy", func(s *Settings) { s.Foreign = "drop" }, "foreign song policy"},
		{"too many waiting", func(s *Settings) { s.MaxWaiting = 1001 }, "at most 1000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := DefaultSettings()
			tt.change(&s)
			err := s.Validate()
			if tt.err == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.err)
			}
		})
	}
}

func TestSettingsFillTheBlanksAndRoundTrip(t *testing.T) {
	s := Settings{Name: "Bar"}
	require.NoError(t, s.Validate())
	assert.Equal(t, fair.Arrival, s.Order)
	assert.Equal(t, "request", s.Room, "the default room level asks for songs")

	path := filepath.Join(t.TempDir(), "settings.json")
	s.HostCode = "4321"
	require.NoError(t, SaveSettings(path, s))
	read, err := LoadSettings(path)
	require.NoError(t, err)
	assert.Equal(t, s, read)

	missing, err := LoadSettings(filepath.Join(t.TempDir(), "none.json"))
	require.NoError(t, err)
	assert.Equal(t, DefaultSettings(), missing)

	api := read.API()
	assert.Equal(t, kmapi.Request, api.Room)
	assert.Equal(t, "4321", api.Codes.Host)
}

func TestTheConfigurationPageStaysOnLoopback(t *testing.T) {
	for _, ok := range []string{"127.0.0.1:8176", "localhost:9000", "[::1]:8176"} {
		assert.NoError(t, checkLoopback(ok), ok)
	}
	for _, bad := range []string{":8176", "0.0.0.0:8176", "192.168.1.5:8176"} {
		assert.Error(t, checkLoopback(bad), bad)
	}
}

func TestEveningWords(t *testing.T) {
	assert.True(t, isWord("fd590bf4ef11f152"))
	assert.False(t, isWord(""))
	assert.False(t, isWord("not-a-word"), "KM Remote keeps letters and digits only")
}

func TestKeptHexSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "id")
	a, err := keptHex(path, 8)
	require.NoError(t, err)
	assert.Len(t, a, 16)
	b, err := keptHex(path, 8)
	require.NoError(t, err)
	assert.Equal(t, a, b)
}

func TestUpdateActions(t *testing.T) {
	release := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"schema":1,"version":"9.0.0","url":"https://example.com/release"}`))
	}))
	defer release.Close()
	m := &Manager{cfg: Config{Updates: updates.New(updates.Options{App: updates.QueueManager, Version: "1.0.0",
		URL: release.URL, File: filepath.Join(t.TempDir(), "updates.json")})}}
	act := func(m *Manager, action string) (int, updateDTO) {
		r := httptest.NewRequest("POST", "/admin/update/"+action, nil)
		r.SetPathValue("action", action)
		w := httptest.NewRecorder()
		m.updateAction(w, r)
		var d updateDTO
		_ = json.Unmarshal(w.Body.Bytes(), &d)
		return w.Code, d
	}

	code, d := act(m, "check")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, updateDTO{Checks: true, Enabled: true, Version: "1.0.0", Newer: "9.0.0",
		Page: "https://example.com/release"}, d)
	code, _ = act(m, "download")
	assert.Equal(t, http.StatusNotFound, code, "the page follows its links itself")
	var opened []string
	m.cfg.OpenURL = func(url string) { opened = append(opened, url) }
	_, d = act(m, "download")
	assert.True(t, d.Opens)
	assert.Equal(t, []string{"https://example.com/release"}, opened)
	_, d = act(m, "skip")
	assert.Empty(t, d.Newer)
	_, d = act(m, "off")
	assert.False(t, d.Enabled)
	code, _ = act(m, "unknown")
	assert.Equal(t, http.StatusNotFound, code)
	code, _ = act(&Manager{}, "check")
	assert.Equal(t, http.StatusNotFound, code, "a copy that does not check")
}
