package webui

import (
	"net/http"
	"strings"
)

// openOutside opens one of the app's outside links in the system's browser; see
// Options.OpenURL. It takes only links the app shows, because any page in a
// browser on this computer can send a request here.
func (s *Server) openOutside(w http.ResponseWriter, r *http.Request) {
	if s.openURL == nil {
		http.NotFound(w, r)
		return
	}
	url := r.FormValue("url")
	if !s.showsLink(url) {
		http.Error(w, "not one of this app's links", http.StatusForbidden)
		return
	}
	s.openURL(url)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) showsLink(url string) bool {
	if strings.HasPrefix(url, youtubeResults) {
		return true
	}
	n := s.updateNotice()
	return n.Update != nil && (url == n.Link || url == n.Update.URL)
}
