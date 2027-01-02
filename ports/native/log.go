package main

import (
	"io"
	"log/slog"
	"regexp"
	"slices"
)

// Where a log line can name a place on somebody's network. The default log
// leaves it out, because logs end up in reports.
var (
	addressKeys = []string{"addr", "was", "from", "using", "others"}
	address     = regexp.MustCompile(`\d{1,3}(\.\d{1,3}){3}(:\d+)?|\[[0-9A-Fa-f:.]+(%\w+)?\](:\d+)?`)
	lookedUp    = regexp.MustCompile(`lookup [^\s:]+`)
)

const hidden = "(address)"

// lineOptions says what a log line holds. A verbose one holds everything.
func lineOptions(verbose bool) *slog.HandlerOptions {
	if verbose {
		return &slog.HandlerOptions{Level: slog.LevelDebug}
	}
	return &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		switch a.Value.Kind() {
		case slog.KindString, slog.KindAny:
		default:
			return a
		}
		if _, ok := a.Value.Any().(slog.Level); ok {
			return a
		}
		if slices.Contains(addressKeys, a.Key) {
			return slog.String(a.Key, hidden)
		}
		text := address.ReplaceAllString(a.Value.String(), hidden)
		return slog.String(a.Key, lookedUp.ReplaceAllString(text, "lookup "+hidden))
	}}
}

func textLog(w io.Writer, verbose bool) slog.Handler {
	return slog.NewTextHandler(w, lineOptions(verbose))
}
