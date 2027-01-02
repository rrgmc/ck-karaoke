package webui

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/protocol"
)

// pageData is what every full page template receives.
type pageData struct {
	// Lang is the language the page is rendered in. page sets it from the
	// request.
	Lang       i18n.Lang
	Title      string
	Nav        string
	Online     bool
	DeviceAddr string
	// QueueCount is what the tab badge shows on a full page render; after that
	// it is kept current over the event stream.
	QueueCount int
	// OfflineReason explains why the device is unavailable, so the banner can
	// say "busy" rather than a generic "offline".
	OfflineReason flows.Reason
	Catalogue     catalog.Info
	// AppName names the build in the window title.
	AppName string
	// Accent names the build's accent colour, or is empty for the default.
	Accent string
	// PeerApp names the other app on this phone that favorites can be sent
	// to, or is empty.
	PeerApp string
	// Update is the newer version to tell about, if any.
	Update updateNotice
	// OpensOutside loads the script that sends outside links to the server; see
	// Options.OpenURL.
	OpensOutside bool
	// HasSetup marks a backend with a Setup of its own, the queue manager's.
	// The Settings tab is there either way.
	HasSetup bool
	// Caps is what the backend can do, for the tab bar.
	Caps Capabilities
	// HasHost offers the Host tab: this app holds the host level.
	HasHost bool

	Player playerData
	Browse browseData
	Queue  queueData
	Sync   syncData
	Backup backupData
	Setup  setupData
	// Settings is the part of the Settings page every build has.
	Settings settingsData
	Mine     mineData
	Host     hostData
	// SongList is what the Songs tab shows while there is no song list.
	SongList songListState
}

// playerData drives the Now tab and the SSE fragment.
type playerData struct {
	Online   bool
	HasSong  bool
	Title    string
	Artist   string
	SongID   string
	Position string
	Next     string
	Key      int
	Tempo    int
	Volume   int
	Mic      int
	Echo     int
	Lyrics   []string
	Caps     Capabilities
	// FavID is SongID as a number, for the favorites star; zero when the song
	// has no usable id, and then the star is left out.
	FavID int
	// Fav reports whether the song is filed in any favorites folder.
	Fav bool
}

// Browse modes.
const (
	modeSongs   = string(flows.ModeSongs)
	modeArtists = string(flows.ModeArtists)
	// modeFavorites lists folders, and drilling into one lists its songs —
	// structurally the same shape as artists, which is why it reuses the same
	// machinery rather than being a page of its own.
	modeFavorites = string(flows.ModeFavorites)
)

// browseData drives the catalogue page in both its modes.
type browseData struct {
	// Lang is the language of the sentences built here, such as EmptyText.
	Lang    i18n.Lang
	Mode    string
	Query   string
	LanType int
	// Letter narrows the list to one initial: "A".."Z", or "0" for the titles
	// that start with a digit. Empty is the whole alphabet.
	//
	// Navigation state rather than a preference, so it travels in the URL and
	// the browse cookie beside the search text, not in a cookie of its own like
	// the ⋯ toggle.
	Letter   string
	ArtistID int
	// Artist is set when browsing one performer's songs.
	Artist    catalog.Artist
	Languages []catalog.Language

	Songs   []catalog.Song
	Artists []catalog.Artist

	// FolderID and Folder are set when browsing inside one favorites folder,
	// mirroring ArtistID and Artist.
	FolderID int
	Folder   favorites.Folder
	Folders  []favorites.Folder

	// Favorited holds the ids on this page that are in at least one folder, so
	// the star renders filled. Populated in one query per page rather than one
	// per row.
	Favorited map[int]bool

	Total      int
	Offset     int
	Limit      int
	NextOffset int
	HasMore    bool

	// SongQuery and FavQuery are the two remembered search texts. The favorites
	// tab searches folder names, so a song title typed on another tab means
	// nothing there and vice versa — each side of that divide keeps its own, and
	// switching between them swaps the box rather than carrying text across.
	// Query is whichever of the two is currently in the box.
	SongQuery string
	FavQuery  string

	// ShowExtraActions reveals "play next" and "play now" on each row. They are
	// hidden by default because both cut ahead of the reserved list, and a row
	// of a search result is an easy thing to mistap — one guest can reorder
	// everyone else's evening without meaning to. Queueing stays available.
	ShowExtraActions bool

	// Caps is what the backend can do: whether + requests or queues, and
	// whether the play-now controls exist.
	Caps Capabilities
}

// request is the list this state asks package flows for.
func (b browseData) request() flows.BrowseRequest {
	return flows.BrowseRequest{
		Mode: flows.Mode(b.Mode), Text: b.Query, LanType: b.LanType, Letter: b.Letter,
		ArtistID: b.ArtistID, FolderID: b.FolderID, Offset: b.Offset, Limit: b.Limit,
	}
}

// words holds the sentences for this list.
func (b browseData) words() flows.Browse {
	out := flows.Browse{BrowseRequest: b.request(), Artist: b.Artist, Folder: b.Folder, Total: b.Total}
	out.Word(b.Lang)
	return out
}

// fill takes what was read into the page's data.
func (b *browseData) fill(read flows.Browse) {
	b.ArtistID, b.FolderID = read.ArtistID, read.FolderID
	b.Artist, b.Folder, b.Languages = read.Artist, read.Folder, read.Languages
	b.Total, b.NextOffset, b.HasMore = read.Total, read.NextOffset, read.HasMore
	b.Favorited = map[int]bool{}
	for _, song := range read.Songs {
		b.Songs = append(b.Songs, song.Song)
		b.Favorited[song.ID] = song.Favorite
	}
	for _, a := range read.Artists {
		b.Artists = append(b.Artists, a.Artist)
	}
	for _, f := range read.Folders {
		b.Folders = append(b.Folders, f.Folder)
	}
}

// ShowingArtists reports whether the paging list holds artists.
func (b browseData) ShowingArtists() bool { return b.request().ShowingArtists() }

// QueryFor returns the search text belonging to a mode.
func (b browseData) QueryFor(mode string) string {
	if mode == modeFavorites {
		return b.FavQuery
	}
	return b.SongQuery
}

// ShowingFolders reports whether the list holds folders rather than songs.
func (b browseData) ShowingFolders() bool { return b.request().ShowingFolders() }

// InFolder reports whether one favorites folder is open. Sync belongs here too,
// and knowing which folder means it can go straight to that folder's code
// instead of asking again for the one already on screen.
func (b browseData) InFolder() bool { return b.Mode == modeFavorites && b.FolderID != 0 }

// UsesLanguage reports whether the language filter applies to this list.
func (b browseData) UsesLanguage() bool { return b.request().UsesLanguage() }

// UsesLetter reports whether the initial-letter filter belongs here.
func (b browseData) UsesLetter() bool { return b.request().UsesLetter() }

// IsFavorite reports whether a song is filed in any folder.
func (b browseData) IsFavorite(id int) bool { return b.Favorited[id] }

// Is reports whether this is the named mode, for the toggle's active state.
func (b browseData) Is(mode string) bool { return b.Mode == mode }

// Placeholder adapts the search box to what is being listed.
func (b browseData) Placeholder() string { return b.words().Placeholder }

// CountText is the match count, shown beside the language filter rather than on
// a line of its own — it is one short phrase and was costing a whole row.
func (b browseData) CountText() string { return b.words().CountText }

// IsEmpty reports whether the list has no rows, whichever of the three kinds
// of row it is showing.
func (b browseData) IsEmpty() bool {
	switch {
	case b.ShowingFolders():
		return len(b.Folders) == 0
	case b.ShowingArtists():
		return len(b.Artists) == 0
	}
	return len(b.Songs) == 0
}

// EmptyText is what a list with no rows says instead.
func (b browseData) EmptyText() string { return b.words().EmptyText }

// QueryString rebuilds the browse URL for paging and mode links.
func (b browseData) QueryString(offset int) string {
	v := url.Values{}
	if b.Mode != "" {
		v.Set("mode", b.Mode)
	}
	if b.Query != "" {
		v.Set("q", b.Query)
	}
	if b.LanType != 0 {
		v.Set("lan", strconv.Itoa(b.LanType))
	}
	if b.Letter != "" {
		v.Set("letter", b.Letter)
	}
	if b.ArtistID != 0 {
		v.Set("artist", strconv.Itoa(b.ArtistID))
	}
	if b.FolderID != 0 {
		v.Set("folder", strconv.Itoa(b.FolderID))
	}
	if offset > 0 {
		v.Set("offset", strconv.Itoa(offset))
	}
	return v.Encode()
}

// queueData and queueEntry drive the Queue page.
type (
	queueData  = flows.QueueList
	queueEntry = flows.QueuedSong
)

// bannerData drives the connection strip at the top of every page.
type bannerData struct {
	Online     bool
	DeviceAddr string
	Reason     flows.Reason
}

func (s *Server) playerData(st *Status) playerData {
	d := playerData{Online: s.dev.Online(), Caps: s.dev.Capabilities()}
	if st == nil {
		return d
	}
	d.Title, d.Artist, d.SongID = st.Title, "", st.SongID
	d.Next = st.Next
	d.Position = formatDuration(st.Position)
	d.Key, d.Tempo, d.Volume, d.Mic, d.Echo = st.Key, st.Tempo, st.Volume, st.Mic, st.Echo
	d.Lyrics = st.Lyrics
	d.HasSong = st.Title != ""

	// The status carries the song name but not the artist, so fill it in from
	// the catalogue.
	if id, err := strconv.Atoi(st.SongID); err == nil && id > 0 {
		d.FavID = id
		d.Fav = s.isFavorite(context.Background(), id)
	}
	if s.cat() != nil && st.SongID != "" {
		if id, err := strconv.Atoi(st.SongID); err == nil {
			if song, err := s.cat().Song(context.Background(), id); err == nil {
				d.Artist = song.Artist
				if d.Title == "" {
					d.Title = song.Title
				}
			}
		}
	}
	return d
}

func (s *Server) now(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "now.html", pageData{
		Title:  langOf(r).T("Now Playing"),
		Player: s.playerData(s.dev.Status()),
	})
}

func (s *Server) playerFragment(w http.ResponseWriter, r *http.Request) {
	// Same reasoning as the browse fragments: reached from the address bar,
	// these are a dead end rather than a page.
	if !isHTMX(r) {
		http.Redirect(w, r, "/now", http.StatusSeeOther)
		return
	}
	s.fragment(w, r, "_player.html", s.playerData(s.dev.Status()))
}

// isHTMX reports whether the request came from htmx rather than the address bar.
func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

// reset returns to a clean home page.
//
// Navigation state goes — the search text, the mode, whichever artist or folder
// was open — while preferences stay: the language, the sort, and whether the
// queue-skipping actions are shown. Those are choices about how the app works,
// not about where you happen to be standing in it.
//
// It redirects rather than swapping, so the browser reloads in full and opens a
// new event stream. That is the other half of "refresh everything" after a page
// has been open all evening.
func (s *Server) reset(w http.ResponseWriter, r *http.Request) {
	prev := s.recallBrowse(r)
	s.rememberBrowse(w, browseData{Mode: modeSongs, LanType: prev.LanType})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// browseURL is the address the catalogue should show for this state — the same
// parameters minus the fragment plumbing.
func browseURL(b browseData) string {
	if qs := b.QueryString(0); qs != "" {
		return "/?" + qs
	}
	return "/"
}

// browseCookie remembers where you were in the catalogue, so leaving the tab and
// coming back does not throw away the search or the mode.
const browseCookie = "ck_browse"

// actionsCookie remembers whether the queue-skipping actions are revealed.
//
// It is deliberately separate from browseCookie, which clears itself whenever
// the browse state returns to its default — that would take this preference
// with it. Being a cookie also makes it per-device: the phone that sets it
// keeps the extra actions, and every other phone that opens the page gets the
// safe default.
//
// Its value is the server's runID, so it holds only for the current run. The
// app starts with the extra actions hidden, whatever they were when it last
// closed. A session cookie would not do this: the app webviews keep session
// cookies across restarts.
const actionsCookie = "ck_actions"

func (s *Server) rememberShowActions(w http.ResponseWriter, on bool) {
	c := &http.Cookie{
		Name:     actionsCookie,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if on {
		c.Value = s.runID
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (s *Server) recallShowActions(r *http.Request) bool {
	c, err := r.Cookie(actionsCookie)
	return err == nil && c.Value == s.runID
}

// langCookie holds the language chosen on this device, overriding the one the
// browser asks for. Without it the app follows the system language.
const langCookie = "ck_lang"

// recallLang returns the language chosen on this device, or "" when none is,
// or the cookie names a language the app no longer has.
func recallLang(r *http.Request) i18n.Lang {
	c, err := r.Cookie(langCookie)
	if err != nil {
		return ""
	}
	if lang := i18n.Lang(c.Value); slices.Contains(i18n.Supported, lang) {
		return lang
	}
	return ""
}

// setLanguage stores the language picked on the folder list, or clears the
// choice for an empty value, then reloads the page. The reload is what makes
// the switch complete: the page and its event stream both reopen in the new
// language.
func (s *Server) setLanguage(w http.ResponseWriter, r *http.Request) {
	lang := i18n.Lang(r.FormValue("lang"))
	if lang != "" && !slices.Contains(i18n.Supported, lang) {
		http.Error(w, "unknown language", http.StatusBadRequest)
		return
	}
	c := &http.Cookie{
		Name:     langCookie,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if lang != "" {
		c.Value = string(lang)
		c.MaxAge = int((365 * 24 * time.Hour).Seconds())
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Refresh", "true")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ForgetBrowse clears the remembered search and folder. The demo has a song
// list and folders of its own, so neither carries over into it or back.
func ForgetBrowse(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     browseCookie,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// rememberBrowse stores the browse state, or clears it when there is nothing
// worth restoring.
func (s *Server) rememberBrowse(w http.ResponseWriter, b browseData) {
	c := &http.Cookie{
		Name:     browseCookie,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	if b.SongQuery == "" && b.FavQuery == "" && b.LanType == int(s.defaultLan.Load()) && b.Letter == "" &&
		b.ArtistID == 0 && b.FolderID == 0 && b.Mode == modeSongs {
		c.MaxAge = -1
	} else {
		// Not QueryString: that builds addresses, and the parked query has no
		// business appearing in one.
		v := url.Values{}
		v.Set("mode", b.Mode)
		if b.SongQuery != "" {
			v.Set("q", b.SongQuery)
		}
		if b.FavQuery != "" {
			v.Set("fq", b.FavQuery)
		}
		// Always written, even as 0: zero means "all languages", which is a
		// choice, and leaving the key out would make it indistinguishable from
		// never having chosen — so picking All would silently revert.
		v.Set("lan", strconv.Itoa(b.LanType))
		// The letter needs none of that care: there is no default to revert to,
		// so empty is simply the whole alphabet.
		if b.Letter != "" {
			v.Set("letter", b.Letter)
		}
		if b.ArtistID != 0 {
			v.Set("artist", strconv.Itoa(b.ArtistID))
		}
		if b.FolderID != 0 {
			v.Set("folder", strconv.Itoa(b.FolderID))
		}
		c.Value = v.Encode()
		c.MaxAge = int((30 * 24 * time.Hour).Seconds())
	}
	http.SetCookie(w, c)
}

// recallBrowse restores the remembered browse state.
func (s *Server) recallBrowse(r *http.Request) browseData {
	out := browseData{Mode: modeSongs, LanType: int(s.defaultLan.Load())}
	c, err := r.Cookie(browseCookie)
	if err != nil {
		return out
	}
	v, err := url.ParseQuery(c.Value)
	if err != nil {
		return out
	}
	switch v.Get("mode") {
	case modeArtists:
		out.Mode = modeArtists
	case modeFavorites:
		out.Mode = modeFavorites
	}
	out.SongQuery, out.FavQuery = v.Get("q"), v.Get("fq")
	out.Query = out.QueryFor(out.Mode)
	// Present but zero means All was chosen; absent means never chosen.
	if v.Has("lan") {
		out.LanType = atoiDefault(v.Get("lan"), 0)
	}
	out.Letter = normalizeLetter(v.Get("letter"))
	out.ArtistID = atoiDefault(v.Get("artist"), 0)
	out.FolderID = atoiDefault(v.Get("folder"), 0)
	return out
}

// normalizeLetter accepts only what the letter select can produce, so a
// hand-edited URL or a stale cookie cannot put anything else into the state
// that gets echoed back into the page.
func normalizeLetter(s string) string { return flows.NormalizeLetter(s) }

// letterParam reads the letter select.
//
// Present but empty means A–Z was chosen; absent means the control was not on
// screen to be sent, so the remembered choice stands. That is the same
// distinction the language filter draws, and it is needed here for a sharper
// version of the same reason: the select is missing from the favorites list, so hx-include has nothing to pick up there, and switching away and
// back would drop a letter the reader never unset.
func letterParam(q url.Values, remembered string) string {
	if !q.Has("letter") {
		return remembered
	}
	return normalizeLetter(q.Get("letter"))
}

// browse is the catalogue: every song by default, with a search box, and a
// toggle to list artists instead. Choosing an artist lists their songs.
func (s *Server) browse(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// Recalled first so it can supply the fallbacks below.
	prev := s.recallBrowse(r)

	data := browseData{
		Mode:  modeSongs,
		Query: q.Get("q"),
		// Absent means "unchanged", not "back to the default". A URL that names
		// a mode but no language — a bookmark, or a control that does not carry
		// one — would otherwise reset a Portuguese session to English.
		LanType:  atoiDefault(q.Get("lan"), prev.LanType),
		Letter:   letterParam(q, prev.Letter),
		ArtistID: atoiDefault(q.Get("artist"), 0),
		FolderID: atoiDefault(q.Get("folder"), 0),
		Offset:   atoiDefault(q.Get("offset"), 0),
		Limit:    50,
	}
	switch q.Get("mode") {
	case modeArtists:
		data.Mode = modeArtists
	case modeFavorites:
		data.Mode = modeFavorites
	}
	// A folder id only means anything in favorites mode, and arriving with one
	// is how the folder rows link in.
	if data.FolderID != 0 {
		data.Mode = modeFavorites
	}

	// The two search boxes are kept apart. Switching between the favorites tab
	// and the other three swaps the text for that side's own, because the mode
	// toggle sends whatever is currently typed and folder names and song titles
	// are not interchangeable — arriving at favorites with a song title
	// searched folders for it and found none.
	if from := q.Get("from"); from != "" && (from == modeFavorites) != (data.Mode == modeFavorites) {
		data.Query = prev.QueryFor(data.Mode)
	}
	data.SongQuery, data.FavQuery = prev.SongQuery, prev.FavQuery
	if data.Mode == modeFavorites {
		data.FavQuery = data.Query
	} else {
		data.SongQuery = data.Query
	}

	// No parameters at all means the tab bar was tapped rather than a search
	// submitted, so restore where you left off.
	if len(q) == 0 {
		data = prev
		data.Limit = 50
	} else {
		s.rememberBrowse(w, data)
	}

	// Read after the recall above, which builds a fresh browseData and would
	// otherwise drop the preference. The list fragments read it from the cookie
	// too, so "load more" keeps whatever the page was showing without having to
	// carry it in every URL.
	data.ShowExtraActions = s.recallShowActions(r)
	if v := q.Get("actions"); v != "" {
		data.ShowExtraActions = v == "1"
		s.rememberShowActions(w, data.ShowExtraActions)
	}
	data.Lang = langOf(r)
	data.Caps = s.caps()

	if s.cat() == nil {
		// Nothing to browse until a song list arrives: say what it is waiting
		// for instead.
		s.page(w, r, "songlist.html", pageData{
			Title:    langOf(r).T("Songs"),
			SongList: s.songListNow(),
		})
		return
	}

	read, err := s.steps(r).Browse(r.Context(), data.request())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data.fill(read)

	// htmx asks for a fragment when typing (the list), paging (just the next
	// rows, which the Load more button swaps in place of itself), or switching
	// mode (the whole browse block, so the toggle and placeholder update too).
	// Honour ?fragment= only for htmx. The search box pushes its URL into
	// history, and that URL carries fragment=list, so a refresh or a back
	// button lands here as an ordinary navigation asking for a bare fragment —
	// a page with no layout and no way out of it. Treating those as a normal
	// page request makes any such URL, including ones already sitting in
	// somebody's history, render properly again.
	fragment := q.Get("fragment")
	if !isHTMX(r) {
		fragment = ""
	}

	switch fragment {
	case "browse":
		s.fragment(w, r, "_browsepage.html", pageData{Lang: data.Lang, Browse: data, Catalogue: s.catalogue()})
		return
	case "list":
		// Push the clean browse URL rather than letting htmx push the request
		// URL it just built, which is the one carrying fragment=list. The
		// header wins over hx-push-url, and it must be set before the body.
		w.Header().Set("HX-Push-Url", browseURL(data))
		s.fragment(w, r, "_browse.html", data)
		// The count lives up in the filter row, outside the swapped list, so it
		// is updated out of band.
		fmt.Fprintf(w, `<span id="count" class="result-count" hx-swap-oob="true">%s</span>`,
			template.HTMLEscapeString(data.CountText()))
		return
	case "rows":
		s.fragment(w, r, "_rows.html", data)
		return
	}
	s.page(w, r, "browse.html", pageData{Title: read.Title, Browse: data})
}

// steps is package flows at work on this server's machine and databases, in
// the language of a request.
func (s *Server) steps(r *http.Request) flows.Flows { return s.stepsIn(langOf(r)) }

func (s *Server) stepsIn(lang i18n.Lang) flows.Flows {
	return flows.Flows{
		Backend: s.dev, Songs: s.cat(), Favorites: s.favs,
		AllowFolderDelete: s.allowFolderDelete,
		Lang:              lang, Logger: s.logger,
	}
}

func (s *Server) queuePage(w http.ResponseWriter, r *http.Request) {
	s.page(w, r, "queue.html", pageData{Title: langOf(r).T("Queue"), Queue: s.steps(r).Queue(r.Context())})
	s.refreshQueue()
}

func (s *Server) queueFragment(w http.ResponseWriter, r *http.Request) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/queue", http.StatusSeeOther)
		return
	}
	s.fragment(w, r, "_queue.html", s.steps(r).Queue(r.Context()))
	s.refreshQueue()
}

// refreshQueue asks the device for the list in the background, so the page
// updates itself rather than making the reader wait. The reply arrives through
// OnQueue, which publishes it.
func (s *Server) refreshQueue() { s.refresher.Refresh(s.dev, s.logger) }

// PublishQueue pushes a new reserved list to every connected browser.
func (s *Server) PublishQueue(q *Queue) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.publish(eventQueue, "_queue.html", s.stepsIn(i18n.English).DescribeQueue(ctx, q))
	s.publish(eventQueueCount, "_queuecount.html", q.Total)
}

// interactiveTimeout bounds a single button press; see flows.PressTimeout.
const interactiveTimeout = flows.PressTimeout

// deviceCtx bounds a device command and detaches it from the browser request.
func deviceCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), interactiveTimeout)
}

// control handles the transport and audio buttons. Every action returns the
// refreshed player fragment so the UI reflects the device, not a guess.
func (s *Server) control(w http.ResponseWriter, r *http.Request) {
	action := r.PathValue("action")
	amount := atoiDefault(r.FormValue("v"), 0)

	ctx, cancel := deviceCtx()
	defer cancel()

	err := s.dev.Control(ctx, action, amount, atoiDefault(r.FormValue("mic"), 1))
	// A missing echo is not a failure the user should see: returning an error
	// here left the button looking dead, because htmx does not swap on a non-2xx
	// response. Only a genuinely broken connection is worth reporting.
	if err != nil && !errors.Is(err, ErrNotAcknowledged) {
		s.fail(w, r, err)
		return
	}
	if err != nil {
		s.logger.Debug("no echo for control command", "action", action, "error", err)
	}

	// Give the device a moment to report the new state before re-rendering.
	time.Sleep(150 * time.Millisecond)
	s.fragment(w, r, "_player.html", s.playerData(s.dev.Status()))
}

// songAction queues or plays a song.
func (s *Server) songAction(w http.ResponseWriter, r *http.Request) {
	done, err := s.steps(r).SongAction(r.Context(), r.PathValue("action"), r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		// A bad number in the address is nobody's button press.
		if _, bad := strconv.Atoi(r.PathValue("id")); bad == nil {
			withToast(w, toastBad, errorText(langOf(r), err))
		}
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	class := "done-chip"
	if done.Acknowledged {
		class += " done-good"
	}
	fmt.Fprintf(w, `<span class="%s">%s</span>`, class, template.HTMLEscapeString(done.Label))

	// Queueing something changes the list, so pull a fresh one for the Queue tab.
	s.refreshQueue()
	say(w, done.Said)
}

// stepperData and sliderData describe one control row.
//
// The two families behave differently: SetKey and SetTempo take a *delta*
// (sending -1 twice goes from 0 to -2), while the volume controls take an *absolute* level that the device snaps
// to a thirteen-position grid. Treating either like the other made the buttons
// jump erratically or do nothing.
// privacyURL is the folder that holds the privacy policy, one file per
// language.
const privacyURL = "https://github.com/rrgmc/ck-karaoke/blob/master/docs/"

type stepperData struct {
	Label, Action, Reset string
	Value, Up, Down      int
}

type sliderData struct {
	Label, Action, Mic string
	Value, Up, Down    int
}

// parseTemplates parses every template with the functions for one language.
func parseTemplates(lang i18n.Lang) (*template.Template, error) {
	return template.New("").Funcs(templateFuncs(lang)).ParseFS(templateFS, "templates/*.html")
}

func templateFuncs(lang i18n.Lang) template.FuncMap {
	return template.FuncMap{
		// t translates a message, {{t "Remove from %s" .Name}}; tn picks the
		// singular or plural by a count, {{tn .Songs "%d song" "%d songs"}}.
		// Both return plain text, which the template escapes as usual.
		"t":  lang.T,
		"tn": lang.N,
		// th is t for a message that carries markup of its own, such as
		// <strong>. The catalogue is trusted; the arguments are not, so they
		// are escaped before going in.
		"th": func(msg string, args ...any) template.HTML {
			for i, a := range args {
				args[i] = template.HTMLEscapeString(fmt.Sprint(a))
			}
			return template.HTML(lang.T(msg, args...))
		},
		// errtext words an error in this language: a known error gets its
		// message, anything else is shown as it is. For state rendered once
		// per language, such as an event-stream update.
		"errtext": func(err error) string { return errorText(lang, err) },
		"lang":    lang.Tag,
		"asset":   assetURL,
		// The one URL that points outside the app. A helper rather than a
		// string built in the template, because the query has to be
		// percent-encoded and a template has no way to do that.
		"ytSearch": youtubeSearch,
		"privacyURL": func() string {
			if lang == i18n.Portuguese {
				return privacyURL + "PRIVACY.pt-BR.md"
			}
			return privacyURL + "PRIVACY.md"
		},
		"star": func(id int, on, oob bool) starData {
			return starData{ID: id, On: on, OOB: oob}
		},
		"banner": func(online bool, addr string, reason flows.Reason) bannerData {
			return bannerData{Online: online, DeviceAddr: addr, Reason: reason}
		},
		"offline": func(reason flows.Reason, addr string) string {
			return flows.OfflineText(lang, reason, addr)
		},
		"connection": func(online bool) flows.Connection {
			return flows.ConnectionOf(lang, online, "", nil)
		},
		// modes drives the browse toggle. An ordered slice of pairs keeps the
		// buttons in a fixed order, which a map would not.
		"modes": func() []struct{ Mode, Label string } {
			return []struct{ Mode, Label string }{
				{modeSongs, lang.T("Songs")},
				{modeArtists, lang.T("Artists")},
				// Named as well as starred: a star alone left this tab easy
				// to take for another view of the catalogue.
				{modeFavorites, "★ " + lang.T("Favorites")},
			}
		},
		// letters drives the initial-letter select, and is static for the same
		// reason modes is: a fixed, ordered set of options. Deliberately not
		// derived from the catalogue — the counts behind each letter shift with
		// the search box and the language, and the select is only re-rendered
		// when the whole browse block is, so anything computed here would
		// spend most of its life wrong.
		"letters": func() []struct{ Value, Label string } {
			out := make([]struct{ Value, Label string }, 0, 27)
			for c := 'A'; c <= 'Z'; c++ {
				out = append(out, struct{ Value, Label string }{string(c), string(c)})
			}
			// The device files every title beginning with a digit together, so
			// there is one bucket for all ten and "0" is its name.
			return append(out, struct{ Value, Label string }{"0", "0–9"})
		},
		"stepper": func(label, action string, value, lo, hi int, reset string) stepperData {
			// Key and tempo take a delta, so the buttons always carry ±1
			// regardless of where the control currently sits. They are still
			// disabled at the ends so a press cannot run past the range.
			up, down := 1, -1
			if value >= hi {
				up = 0
			}
			if value <= lo {
				down = 0
			}
			return stepperData{
				Label: label, Action: action, Reset: reset, Value: value,
				Up: up, Down: down,
			}
		},
		"slider": func(label, action string, value int, mic string) sliderData {
			// Volumes are absolute and quantised, so each button carries the
			// level one grid position away from what the device reports.
			return sliderData{
				Label: label, Action: action, Mic: mic, Value: value,
				Up:   protocol.VolumeNudge(value, +1),
				Down: protocol.VolumeNudge(value, -1),
			}
		},
		"add": func(a, b int) int { return a + b },
		"signed": func(n int) string {
			if n > 0 {
				return "+" + strconv.Itoa(n)
			}
			return strconv.Itoa(n)
		},
	}
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func atoiDefault(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
