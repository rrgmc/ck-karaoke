package webui

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccentIsOnThePageOnlyWhenChosen(t *testing.T) {
	s, _ := emptyServer(t)
	page := func() string {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/setup", nil))
		return w.Body.String()
	}
	assert.NotContains(t, page(), "data-accent", "the default accent")

	s.accent = AccentAmber
	assert.Contains(t, page(), `data-accent="amber"`)
}

// A name app.css does not know would fall back to the default without a word.
func TestStylesheetDefinesTheAmberAccent(t *testing.T) {
	css, err := staticFS.ReadFile("static/app.css")
	require.NoError(t, err)
	assert.Contains(t, string(css), `:root[data-accent="`+AccentAmber+`"]`)
}
