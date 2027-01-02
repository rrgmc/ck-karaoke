package flows

import (
	"context"
	"strings"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Mode is what the Songs screen lists.
type Mode string

const (
	ModeSongs   Mode = "songs"
	ModeArtists Mode = "artists"
	// ModeFavorites lists folders, and opening one lists its songs, as opening
	// an artist does.
	ModeFavorites Mode = "favorites"
)

// PageSize is how many rows a list shows at a time.
const PageSize = 50

// DefaultLanguage is what the language filter starts on. The song list is
// mostly Portuguese, but the filter opening on one language rather than all of
// them is the point: eleven thousand songs in a language you do not sing is a
// worse starting page than two thousand in one you do.
const DefaultLanguage = "English"

// BrowseRequest says which list to read, and which part of it.
type BrowseRequest struct {
	Mode Mode `json:"mode"`
	// Text is what the search box holds.
	Text string `json:"text"`
	// LanType keeps one language; zero means all of them.
	LanType int `json:"language_id"`
	// Letter keeps one initial: "A".."Z", or "0" for the titles that start
	// with a digit. Empty is the whole alphabet.
	Letter string `json:"letter"`
	// ArtistID and FolderID open one artist or one favorites folder.
	ArtistID int `json:"artist_id"`
	FolderID int `json:"folder_id"`
	// Offset is the first row, and Limit how many; zero means PageSize.
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

// ShowingArtists reports whether the list holds artists. Opening an artist
// shows songs, so the mode alone is not enough to decide.
func (r BrowseRequest) ShowingArtists() bool { return r.Mode == ModeArtists && r.ArtistID == 0 }

// ShowingFolders reports whether the list holds folders rather than songs.
func (r BrowseRequest) ShowingFolders() bool { return r.Mode == ModeFavorites && r.FolderID == 0 }

// UsesLanguage reports whether the language filter applies to this list.
//
// It does not to favorites. A song is in a folder because someone put it there,
// so hiding it because a language was chosen on another tab is surprising. The
// folder list could not honor the filter anyway, since the favorites database
// holds song ids and nothing else: a row saying twelve songs would open showing
// three.
func (r BrowseRequest) UsesLanguage() bool { return r.Mode != ModeFavorites }

// UsesLetter reports whether the initial-letter filter belongs here: the two
// long lists, and only at their top level.
//
// Those are the ones an alphabet helps with: eleven thousand songs and three
// and a half thousand artists. One performer's songs and one folder's contents
// are already short enough to read, and the folder list never reaches the song
// list at all, so it has no AlphaIndex to filter on.
func (r BrowseRequest) UsesLetter() bool {
	if r.ArtistID != 0 || r.FolderID != 0 {
		return false
	}
	return r.Mode == ModeSongs || r.Mode == ModeArtists
}

// activeLetter is the letter actually narrowing this list, which is not the
// same as the one being remembered: the choice survives a visit into an artist
// or a folder, where it does not apply. Anything explaining the list to the
// reader has to ask this rather than reading Letter, or an empty artist page
// blames a letter that was never in force.
func (r BrowseRequest) activeLetter() string {
	if !r.UsesLetter() {
		return ""
	}
	return r.Letter
}

// NormalizeLetter accepts only what the letter filter can offer, and turns
// anything else into the whole alphabet. Validation is catalog's, since it owns
// the bucket numbering.
func NormalizeLetter(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if catalog.AlphaIndexFor(s) == 0 {
		return ""
	}
	return s
}

// Song is one row of a song list.
type Song struct {
	catalog.Song
	// Favorite reports whether the song is in any favorites folder.
	Favorite bool `json:"favorite"`
}

// Artist is one row of the artist list.
type Artist struct {
	catalog.Artist
	CountText string `json:"count_text"`
}

// Folder is one favorites folder in a list.
type Folder struct {
	favorites.Folder
	CountText string `json:"count_text"`
}

// Browse is one part of a list, and the sentences around it. The request in it
// is what was read: an artist or a folder that is gone is zero again.
type Browse struct {
	BrowseRequest

	// Title names the list, and Placeholder is for its empty search box.
	Title       string `json:"title"`
	Placeholder string `json:"placeholder"`
	// CountText is the number of matches.
	CountText string `json:"count_text"`
	// EmptyText is what to say in place of a list with no rows.
	EmptyText string `json:"empty_text"`
	// LanguageFilter and LetterFilter say which filters this list offers.
	LanguageFilter bool `json:"language_filter"`
	LetterFilter   bool `json:"letter_filter"`

	// Artist and Folder are the open ones.
	Artist    catalog.Artist     `json:"artist"`
	Folder    favorites.Folder   `json:"folder"`
	Languages []catalog.Language `json:"languages"`

	// One of these holds the rows.
	Songs   []Song   `json:"songs"`
	Artists []Artist `json:"artists"`
	Folders []Folder `json:"folders"`

	Total      int  `json:"total"`
	NextOffset int  `json:"next_offset"`
	HasMore    bool `json:"has_more"`
}

// Word fills in the sentences.
func (b *Browse) Word(lang i18n.Lang) {
	b.Title = b.title(lang)
	b.Placeholder = b.placeholder(lang)
	b.CountText = b.countText(lang)
	b.EmptyText = b.emptyText(lang)
	b.LanguageFilter, b.LetterFilter = b.UsesLanguage(), b.UsesLetter()
}

func (b *Browse) title(l i18n.Lang) string {
	switch {
	case b.ArtistID != 0:
		return b.Artist.Name
	case b.FolderID != 0:
		return b.Folder.Name
	case b.Mode == ModeArtists:
		return l.T("Artists")
	case b.Mode == ModeFavorites:
		return l.T("Favorites")
	}
	return l.T("Songs")
}

// placeholder adapts the search box to what is being listed.
func (b *Browse) placeholder(l i18n.Lang) string {
	switch {
	case b.ArtistID != 0:
		return l.T("Search within %s", b.Artist.Name)
	case b.FolderID != 0:
		return l.T("Search within %s", b.Folder.Name)
	case b.Mode == ModeArtists:
		return l.T("Search artists")
	case b.Mode == ModeFavorites:
		return l.T("Search folders")
	}
	return l.T("Song title or number")
}

func (b *Browse) countText(l i18n.Lang) string {
	switch {
	case b.ShowingArtists():
		return l.N(b.Total, "%d artist", "%d artists")
	case b.ShowingFolders():
		return l.N(b.Total, "%d folder", "%d folders")
	}
	return songCount(l, b.Total)
}

func songCount(l i18n.Lang, n int) string { return l.N(n, "%d song", "%d songs") }

// emptyText says why a list has no rows: there are three kinds of list, and
// the search box and the letter filter can each be the cause.
func (b *Browse) emptyText(l i18n.Lang) string {
	q, letter := b.Text, b.activeLetter()
	// Only the digit bucket differs from what a sentence needs: "0" is not
	// what it means.
	phrase := letter
	if letter == "0" {
		phrase = l.T("a digit")
	}
	switch {
	case b.ShowingFolders():
		if q != "" {
			return l.T("No folders match “%s”.", q)
		}
		return l.T("No folders yet.")

	case b.ShowingArtists():
		switch {
		case q != "" && letter != "":
			return l.T("No artists starting with %s match “%s”.", phrase, q)
		case q != "":
			return l.T("No artists match “%s”.", q)
		case letter != "":
			return l.T("No artists start with %s.", phrase)
		}
		// Only a language filter can empty the whole artist list, and saying so
		// would be guessing at the cause.
		return l.T("No artists here.")

	// An empty folder is worth its own words: it is the one case with an
	// obvious next step rather than a filter to loosen.
	case b.FolderID != 0 && q == "":
		return l.T("This folder is empty. Star a song to file it here.")

	case q != "" && letter != "":
		return l.T("No songs starting with %s match “%s”.", phrase, q)
	case q != "":
		return l.T("Nothing matches “%s”.", q)
	case letter != "":
		return l.T("No songs start with %s.", phrase)
	}
	return l.T("No songs here.")
}

// DefaultLanguageID is the language a first visit browses in, or zero for all
// of them while there is no song list.
func (f Flows) DefaultLanguageID(ctx context.Context) int {
	if f.Songs == nil {
		return 0
	}
	return f.Songs.LanTypeNamed(ctx, DefaultLanguage)
}

// Browse reads one part of a list. Without a song list only the folders can be
// listed; anything else is ErrNoSongList.
func (f Flows) Browse(ctx context.Context, r BrowseRequest) (Browse, error) {
	if r.Limit <= 0 {
		r.Limit = PageSize
	}
	switch r.Mode {
	case ModeSongs, ModeArtists, ModeFavorites:
	default:
		r.Mode = ModeSongs
	}
	// A folder id only means anything among the favorites.
	if r.FolderID != 0 {
		r.Mode = ModeFavorites
	}
	r.Letter = NormalizeLetter(r.Letter)

	out := Browse{BrowseRequest: r, Languages: []catalog.Language{},
		Songs: []Song{}, Artists: []Artist{}, Folders: []Folder{}}
	if f.Songs == nil && !r.ShowingFolders() {
		return out, f.fail(ErrNoSongList)
	}
	if f.Songs != nil {
		langs, err := f.Songs.Languages(ctx)
		if err != nil {
			f.log().Error("listing languages", "error", err)
		}
		out.Languages = append(out.Languages, langs...)
	}
	if out.ArtistID != 0 {
		if a, err := f.Songs.Artist(ctx, out.ArtistID); err == nil {
			out.Artist = a
		} else {
			// The artist went away; fall back to the full list rather than an
			// error.
			f.log().Warn("unknown artist", "id", out.ArtistID, "error", err)
			out.ArtistID = 0
		}
	}
	if out.FolderID != 0 {
		if fo, err := f.Favorites.Folder(ctx, out.FolderID); err == nil {
			out.Folder = fo
		} else {
			// Another device may have deleted it while this one was looking at
			// it. Fall back to the folder list rather than an error.
			f.log().Warn("unknown folder", "id", out.FolderID, "error", err)
			out.FolderID = 0
		}
	}

	n, err := f.rows(ctx, &out)
	if err != nil {
		return out, f.fail(err)
	}
	out.NextOffset = out.Offset + n
	out.HasMore = !out.ShowingFolders() && out.NextOffset < out.Total
	out.Word(f.Lang)
	return out, nil
}

// rows reads the rows the request calls for, and returns how many there are.
func (f Flows) rows(ctx context.Context, out *Browse) (int, error) {
	if out.ShowingFolders() {
		folders, err := f.Favorites.Folders(ctx)
		if err != nil {
			return 0, err
		}
		for _, fo := range matchFolders(folders, out.Text) {
			out.Folders = append(out.Folders, Folder{fo, songCount(f.Lang, fo.Songs)})
		}
		out.Total = len(out.Folders)
		return out.Total, nil
	}

	q := catalog.Query{
		Text: out.Text, ArtistID: out.ArtistID, Offset: out.Offset, Limit: out.Limit,
		// A song search never widens to the performer's name: the Artists mode
		// does that, and inside one artist it would match every one of their
		// songs regardless of the query.
		MatchArtist: false,
		// Empty wherever the filter is not on screen, so a list can never be
		// narrowed by something with no visible switch.
		Alpha: catalog.AlphaIndexFor(out.activeLetter()),
	}
	// Favorites ignore the language filter. LanType itself is left alone, so the
	// choice survives the visit.
	if out.UsesLanguage() {
		q.LanType = out.LanType
	}

	if out.ShowingArtists() {
		artists, total, err := f.Songs.SearchArtists(ctx, q)
		if err != nil {
			return 0, err
		}
		for _, a := range artists {
			out.Artists = append(out.Artists, Artist{a, songCount(f.Lang, a.Songs)})
		}
		out.Total = total
		return len(artists), nil
	}

	// Inside a folder the song list does the searching, filtering and paging;
	// it just works over the set of ids the favorites database supplies. The
	// slice must not be nil: an empty folder must find nothing, not everything.
	if out.FolderID != 0 {
		ids, err := f.Favorites.SongIDs(ctx, out.FolderID)
		if err != nil {
			return 0, err
		}
		if ids == nil {
			ids = []int{}
		}
		q.IDs = ids
	}
	songs, total, err := f.Songs.Search(ctx, q)
	if err != nil {
		return 0, err
	}
	ids := make([]int, len(songs))
	for i, sg := range songs {
		ids[i] = sg.ID
	}
	starred, err := f.Favorites.FavoritedIDs(ctx, ids)
	if err != nil {
		return 0, err
	}
	for _, sg := range songs {
		out.Songs = append(out.Songs, Song{sg, starred[sg.ID]})
	}
	out.Total = total
	return len(songs), nil
}

// matchFolders filters the folder list by the search box. Folders are few
// enough that this is cheaper than a query, and it keeps folder search
// case-insensitive like everything else.
func matchFolders(folders []favorites.Folder, query string) []favorites.Folder {
	query = strings.ToUpper(strings.TrimSpace(query))
	if query == "" {
		return folders
	}
	var out []favorites.Folder
	for _, f := range folders {
		if strings.Contains(strings.ToUpper(f.Name), query) {
			out = append(out, f)
		}
	}
	return out
}
