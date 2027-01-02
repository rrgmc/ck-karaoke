package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// PreferencesFile is where the preferences are kept, in the data folder. A file
// that cannot be read is renamed to DamagedPreferencesFile.
const (
	PreferencesFile        = "preferences.json"
	DamagedPreferencesFile = "preferences.damaged.json"
)

// How long the filters of the song list are remembered, and the row in it.
const (
	filtersLast = 30 * 24 * time.Hour
	rowLasts    = 2 * time.Hour
)

// stored is the preferences as the file holds them. An unknown key is ignored
// and a missing one is its default, so an older and a newer build read it.
type stored struct {
	// Language is the one chosen in the app. Empty follows the device.
	Language i18n.Lang `json:"language,omitempty"`
	// Address is the one typed in the app. Empty searches.
	Address string `json:"address,omitempty"`
	// Place is where the song list was left.
	Place *storedPlace `json:"place,omitempty"`
}

type storedPlace struct {
	Left          time.Time  `json:"left"`
	Mode          flows.Mode `json:"mode"`
	SongText      string     `json:"song_text,omitempty"`
	FavoritesText string     `json:"favorites_text,omitempty"`
	// LanguageID is always written: zero means every language, which is a
	// choice.
	LanguageID int    `json:"language_id"`
	Letter     string `json:"letter,omitempty"`
	ArtistID   int    `json:"artist_id,omitempty"`
	FolderID   int    `json:"folder_id,omitempty"`
	Row        int    `json:"row,omitempty"`
}

// preferences are held in memory, and written at each change.
type preferences struct {
	path   string
	logger *slog.Logger

	mu   sync.Mutex
	held stored
}

// readPreferences reads the file in dir. A missing one is an app that starts
// for the first time.
func readPreferences(dir string, logger *slog.Logger) *preferences {
	p := &preferences{path: filepath.Join(dir, PreferencesFile), logger: logger}
	raw, err := os.ReadFile(p.path)
	if errors.Is(err, os.ErrNotExist) {
		return p
	}
	if err == nil {
		err = json.Unmarshal(raw, &p.held)
	}
	if err != nil {
		logger.Warn("the preferences cannot be read; starting without them", "file", p.path, "error", err)
		p.held = stored{}
		if err := os.Rename(p.path, filepath.Join(dir, DamagedPreferencesFile)); err != nil {
			logger.Warn("keeping the damaged preferences", "error", err)
		}
	}
	if !slices.Contains(i18n.Supported, p.held.Language) {
		p.held.Language = ""
	}
	return p
}

func (p *preferences) get() stored {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.held
}

// change edits the preferences and writes them, under the lock so that two
// changes are written in order.
func (p *preferences) change(edit func(*stored)) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	edit(&p.held)
	if err := p.write(); err != nil {
		p.logger.Warn("keeping the preferences", "file", p.path, "error", err)
		return fmt.Errorf("keeping the preferences: %w", err)
	}
	return nil
}

// write goes through a second file, so that an app that ends in the middle
// leaves no half of one.
func (p *preferences) write() error {
	data, err := json.MarshalIndent(p.held, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p.path), ".preferences-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(append(data, '\n'))
	err = errors.Join(werr, tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), p.path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// Preferences is what the person chose in the app.
type Preferences struct {
	// Language is the chosen language's tag, or empty while the app follows the
	// device. Speaks is the one in use.
	Language string `json:"language"`
	Speaks   string `json:"speaks"`
	// Languages are the ones to choose from.
	Languages []Language `json:"languages"`
	// Address is the machine's address typed in the app, or empty while the app
	// searches for it.
	Address string `json:"address"`
	// ShowActions shows the buttons that play a song next or at once. It is off
	// at each start.
	ShowActions bool `json:"show_actions"`
}

// Language is a language of the app.
type Language struct {
	// Tag is for SetLanguage, such as "pt-BR". Name is the language's name in
	// itself.
	Tag  string `json:"tag"`
	Name string `json:"name"`
}

// Languages lists the languages of the app.
func Languages() []Language {
	out := make([]Language, len(i18n.Supported))
	for i, l := range i18n.Supported {
		out[i] = Language{Tag: l.Tag(), Name: l.Name()}
	}
	return out
}

// Words is every text of the app in one language, by its English text. A text
// with values in it is a fmt format string. The steps answer with such
// sentences complete, so a screen needs only the plain ones from here.
type Words struct {
	Language string            `json:"language"`
	Words    map[string]string `json:"words"`
}

// WordsFor gives the words in the first of the device's languages that the app
// has, or in English. It is for a screen that is drawn before the session opens.
func WordsFor(languages ...string) Words { return wordsIn(i18n.Match(languages...)) }

func wordsIn(lang i18n.Lang) Words { return Words{Language: lang.Tag(), Words: lang.Words()} }

// Place is where somebody left the song list.
type Place struct {
	// Request reads the list again, from its first row.
	Request flows.BrowseRequest `json:"request"`
	// Row is the first row that was on the screen. Zero after two hours.
	Row int `json:"row"`
	// SongText is the search among songs and artists, and FavoritesText the one
	// among the favorites. The one that is not in Request waits for its list.
	SongText      string `json:"song_text"`
	FavoritesText string `json:"favorites_text"`
}

// place turns what was kept into a Place. language is the one to start with.
func (p *storedPlace) place(language int, now time.Time) Place {
	if p == nil || now.Sub(p.Left) > filtersLast {
		return Place{Request: flows.BrowseRequest{Mode: flows.ModeSongs, LanType: language, Limit: flows.PageSize}}
	}
	out := Place{SongText: p.SongText, FavoritesText: p.FavoritesText, Request: flows.BrowseRequest{
		Mode: p.Mode, LanType: p.LanguageID, Letter: flows.NormalizeLetter(p.Letter),
		ArtistID: p.ArtistID, FolderID: p.FolderID, Limit: flows.PageSize,
	}}
	switch p.Mode {
	case flows.ModeFavorites:
		out.Request.Text = p.FavoritesText
	case flows.ModeArtists:
		out.Request.Text = p.SongText
	default:
		out.Request.Mode, out.Request.Text = flows.ModeSongs, p.SongText
	}
	if now.Sub(p.Left) <= rowLasts {
		out.Row = p.Row
	}
	return out
}

// kept is the place after the list of r was left at row. before is the one
// kept until now.
func (p *storedPlace) kept(r flows.BrowseRequest, row int, now time.Time) *storedPlace {
	out := &storedPlace{Left: now, Mode: r.Mode, LanguageID: r.LanType, Letter: flows.NormalizeLetter(r.Letter),
		ArtistID: r.ArtistID, FolderID: r.FolderID, Row: max(row, 0)}
	if p != nil {
		out.SongText, out.FavoritesText = p.SongText, p.FavoritesText
	}
	if r.Mode == flows.ModeFavorites {
		out.FavoritesText = r.Text
	} else {
		out.SongText = r.Text
	}
	return out
}
