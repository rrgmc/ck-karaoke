package flows

import (
	"net/url"
	"strings"
)

// YouTubeResults is what every YouTubeURL starts with.
const YouTubeResults = "https://www.youtube.com/results?search_query="

// YouTubeURL is a YouTube search for one song.
//
// It is always an https address, never a youtube:// scheme: the system hands it
// to the YouTube app when that is installed, and to a browser otherwise.
//
// The artist can be empty: some songs carry no performer, and searching
// " - SOME TITLE" is a worse query than the title on its own, so the separator
// is written only when there is something to its left. The artist is also
// truncated to 24 characters by the device, as in "Zezé Di Camargo e Lucian",
// which YouTube copes with and this does not try to repair.
func YouTubeURL(artist, title string) string {
	q := strings.TrimSpace(title)
	if a := strings.TrimSpace(artist); a != "" {
		q = a + " - " + q
	}
	return YouTubeResults + url.QueryEscape(q)
}
