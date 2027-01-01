package webui

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOutsideLinksGoToTheSystemsBrowser(t *testing.T) {
	s := updatesServer(t, `{}`)
	open := func(link string) int {
		return postSettings(s, "/open", url.Values{"url": {link}}.Encode()).Code
	}
	release, song := "https://example.com/release", youtubeSearch("Ana & Léo", "50% (ao vivo)")
	assert.Equal(t, http.StatusNotFound, open(song), "a browser opens its links itself")
	assert.NotContains(t, get(s, "/"), "outside.js")

	var opened []string
	s.openURL = func(link string) { opened = append(opened, link) }
	assert.Contains(t, get(s, "/"), "outside.js")
	assert.Equal(t, http.StatusNoContent, open(song))
	assert.Equal(t, http.StatusForbidden, open(release), "no notice shows it yet")
	postSettings(s, "/updates/check", "")
	assert.Equal(t, http.StatusNoContent, open(release))
	assert.Equal(t, http.StatusForbidden, open("https://example.com/other"))
	assert.Equal(t, http.StatusForbidden, open("file:///etc/hosts"))
	assert.Equal(t, []string{song, release}, opened)
}
