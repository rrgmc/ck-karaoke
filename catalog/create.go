package catalog

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// createSchema is the part of the device's schema this package reads.
const createSchema = `
create table TableDBInfo (ProjectName text, ProductID int, DBVersion int);
create table TableLan (LanType int, LanName_EG text);
create table TableSinger (
	SingerIndex int, SingerName text, FirstWord text, AlphaIndex int, LanType int);
create table TableSong (
	SongIndex int, SongName text, SingerName text, LanType int,
	FirstWord text, AlphaIndex int);
create table TableSongSinger (SongIndex int, SingerIndex int);
`

// Create writes a new song database holding songs, with the device's schema.
// It is for a list that does not come from a device, such as the demo's.
// project names the list, as Info reports it. The file must not exist.
func Create(path, project string, songs []Song) (err error) {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("creating %s: %w", path, os.ErrExist)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	defer func() {
		if err = errors.Join(err, db.Close()); err != nil {
			os.Remove(path)
		}
	}()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		if err == nil {
			_, err = tx.Exec(query, args...)
		}
	}

	exec(createSchema)
	exec(`insert into TableDBInfo values (?, 0, 1)`, project)
	languages := map[int]bool{}
	artists := map[string]int{}
	for _, s := range songs {
		if !languages[s.LanType] {
			languages[s.LanType] = true
			exec(`insert into TableLan values (?, ?)`, s.LanType, s.Language)
		}
		artist, ok := artists[s.Artist]
		if !ok {
			artist = len(artists) + 1
			artists[s.Artist] = artist
			word := firstWord(s.Artist)
			exec(`insert into TableSinger values (?, ?, ?, ?, ?)`,
				artist, s.Artist, word, alphaIndex(word), s.LanType)
		}
		word := firstWord(s.Title)
		exec(`insert into TableSong values (?, ?, ?, ?, ?, ?)`,
			s.ID, s.Title, s.Artist, s.LanType, word, alphaIndex(word))
		exec(`insert into TableSongSinger values (?, ?)`, s.ID, artist)
	}
	if err != nil {
		return fmt.Errorf("filling %s: %w", path, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("filling %s: %w", path, err)
	}
	return nil
}

// firstWord is the device's FirstWord: the name without accents and
// punctuation, in upper case, cut to 19 characters.
func firstWord(name string) string {
	word := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return r
		case unicode.IsSpace(r), r == '-':
			return ' '
		}
		return -1
	}, strings.ToUpper(foldAccents(name)))
	word = strings.Join(strings.Fields(word), " ")
	if utf8.RuneCountInString(word) > 19 {
		word = string([]rune(word)[:19])
	}
	return word
}

// alphaIndex is the device's AlphaIndex for a FirstWord.
func alphaIndex(word string) int {
	if word == "" {
		return 0
	}
	if unicode.IsDigit(rune(word[0])) {
		return AlphaIndexFor("0")
	}
	return AlphaIndexFor(word[:1])
}
