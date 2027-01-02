package webui

import (
	"net/http"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// hostData drives the Host page.
type hostData struct {
	Lang    i18n.Lang
	Evening flows.Evening
	// Error is a message about the last action, already translated.
	Error string
}

func (s *Server) hostData(r *http.Request) hostData {
	d := hostData{Lang: langOf(r)}
	// The callers have asked HasHost. If the level went away since, the page
	// says so in place of the evening.
	evening, err := s.steps(r).Evening(r.Context())
	if err != nil {
		d.Error = errorText(d.Lang, err)
	}
	d.Evening = evening
	return d
}

func (s *Server) hostPage(w http.ResponseWriter, r *http.Request) {
	if !s.steps(r).HasHost() {
		http.NotFound(w, r)
		return
	}
	s.page(w, r, "host.html", pageData{Title: langOf(r).T("Host"), Host: s.hostData(r)})
}

func (s *Server) hostFragment(w http.ResponseWriter, r *http.Request) {
	if !s.steps(r).HasHost() {
		http.NotFound(w, r)
		return
	}
	s.fragment(w, r, "_host.html", s.hostData(r))
}

// hostAction runs one action and answers with the refreshed page block.
func (s *Server) hostAction(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.HasHost() {
		http.NotFound(w, r)
		return
	}
	err := steps.HostAction(r.Context(), r.PathValue("action"), r.FormValue("id"), r.FormValue("value"))
	d := s.hostData(r)
	if err != nil {
		d.Error = errorText(d.Lang, err)
	}
	s.fragment(w, r, "_host.html", d)
}
