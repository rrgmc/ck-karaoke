package webui

import "github.com/rrgmc/ck-karaoke/flows"

// youtubeSearch is the helper behind {{ytSearch .Artist .Title}}: a YouTube
// search for one song, as an ordinary https URL.
//
// Always https://www.youtube.com/…, never a youtube:// scheme. One page serves
// all three front ends, and both app wrappers hand any host that is not
// loopback to the system rather than loading it — so https reaches the YouTube
// app through its universal links on iOS and its intent filter on Android, and
// a desktop browser gets something it can simply open. A custom scheme would
// reach none of those, and on iOS it would be actively harmful: WKWebView
// cannot load it, so the navigation fails, and a failed navigation is exactly
// how that app decides the local server has died — it stops and restarts it.
// See RootViewController.showLoadFailure.
//
// The result is a whole href and must never be spliced into an existing query
// string. In href="{{ytSearch …}}" html/template applies urlFilter then
// urlNormalizer, which leaves valid %XX alone; after a ? it would apply
// urlEscaper instead, which re-encodes % and would turn every escape into
// %25XX. Returning a plain string rather than a template.URL keeps urlFilter in
// that pipeline, so a scheme other than http(s) would be defanged rather than
// quietly shipped.
func youtubeSearch(artist, title string) string {
	return flows.YouTubeURL(artist, title)
}

const youtubeResults = flows.YouTubeResults
