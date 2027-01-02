package webui

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Toast severities.
const (
	toastInfo = string(flows.ToneInfo)
	toastGood = string(flows.ToneGood)
	toastWarn = string(flows.ToneWarn)
	toastBad  = string(flows.ToneBad)
)

// toastHTML renders one notification.
//
// The element removes itself when its animation finishes, so notifications do
// not pile up invisibly in the DOM over a long session. That is the one place a
// line of inline script earns its keep — a CSS animation can hide a toast but
// cannot take it out of the document.
func toastHTML(level, message string) string {
	return fmt.Sprintf(`<div class="toast-item toast-%s" role="status" onanimationend="this.remove()">%s</div>`,
		template.HTMLEscapeString(level), template.HTMLEscapeString(message))
}

// oobToast wraps a toast so htmx grafts it onto the notification area of
// whatever page is open, regardless of what the response was actually for.
func oobToast(level, message string) string {
	return fmt.Sprintf(`<div id="toasts" hx-swap-oob="afterbegin">%s</div>`,
		toastHTML(level, message))
}

// notify sends a toast to every connected browser. Used for things nobody asked
// for, like the device dropping off.
//
// The message is English, translated for each page's language as it is sent;
// with arguments, it is a format string as for i18n.Lang.T.
func (s *Server) notify(level, message string, args ...any) {
	s.hub.publish(eventToast, func(lang i18n.Lang) string {
		return toastHTML(level, lang.T(message, args...))
	})
}

// withToast appends an out-of-band toast to a response already being written.
// Used for the result of an action, so the notification lands on the page that
// triggered it even if the swap target is somewhere else entirely. The message
// is already in the page's language.
func withToast(w http.ResponseWriter, level, message string) {
	fmt.Fprint(w, oobToast(level, message))
}

// say is withToast for a sentence of package flows. An empty one is left out.
func say(w http.ResponseWriter, said flows.Said) {
	if said.Text != "" {
		withToast(w, string(said.Tone), said.Text)
	}
}
