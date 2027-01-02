package webui

import (
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// errorText words an error for the page; see flows.Fail.
func errorText(lang i18n.Lang, err error) string { return flows.ErrorText(lang, err) }
