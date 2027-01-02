// Package flows is what the apps do, step by step, without a screen.
//
// A step is what one button or one field does: queue a song, file a favorite,
// read a code, rename a folder. It checks the input, acts on the karaoke
// machine or the databases, and answers with a result and the sentence to show.
// The web pages (package webui) and the native apps (package session) call the
// same steps, so they behave and read alike.
//
// Results are plain structs with json tags, because the native apps receive
// them as JSON. They hold no functions, channels or live state.
package flows

import (
	"io"
	"log/slog"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/updates"
)

// Flows is what the steps work on. It holds no state of its own, so it is
// cheap to make and safe to use from several goroutines.
type Flows struct {
	// Backend is the karaoke machine.
	Backend Backend
	// Songs is the song list, or nil while there is none.
	Songs *catalog.DB
	// Favorites is the favorites database, or nil without one.
	Favorites *favorites.DB
	// AllowFolderDelete lets DeleteFolder delete a folder with its songs.
	AllowFolderDelete bool
	// NameFile keeps the name the unit shows beside songs queued from here; see
	// SaveName. Empty offers no name to change.
	NameFile string
	// AppName names the app in the notice about a newer version.
	AppName string
	// Updates checks for newer versions, or is nil in a copy that does not.
	Updates *updates.Checker
	// Lang is the language of the sentences.
	Lang i18n.Lang
	// Logger receives what is worth a line in the log. Optional.
	Logger *slog.Logger
}

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func (f Flows) log() *slog.Logger {
	if f.Logger == nil {
		return quiet
	}
	return f.Logger
}
