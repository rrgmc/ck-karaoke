package webui

import (
	"errors"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// knownErrors pairs the errors of the pages themselves with what to tell the
// user. Package flows words the others.
var knownErrors = []struct {
	err error
	msg string
}{
	{errNothingIncoming, "Nothing was received, or it was already added."},
	{errSongListDownload, "The song list could not be downloaded. It will be tried again on the next connection."},
	{errSongListTooLarge, "That file is too large to be a song list."},
	{errNotSongList, "That file is not a song list from a karaoke device."},
	{errNoFile, "No file was chosen."},
}

// errorText words an error for the page; see flows.Fail.
func errorText(lang i18n.Lang, err error) string {
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			return lang.T(k.msg)
		}
	}
	return flows.ErrorText(lang, err)
}
