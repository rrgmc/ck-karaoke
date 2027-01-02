package webui

import (
	"net/http"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// updateNotice is the notice about a newer version, at the top of every page.
type updateNotice = flows.UpdateNotice

func (s *Server) updateNotice() updateNotice { return s.stepsIn(i18n.English).UpdateNotice() }

// publishUpdate pushes the notice, or its absence, to every open page.
func (s *Server) publishUpdate() {
	s.publish(eventUpdate, "_update.html", s.updateNotice())
}

// checkForUpdate looks for a newer version at once and answers with the
// refreshed Settings part. The notice itself arrives over the event stream.
func (s *Server) checkForUpdate(w http.ResponseWriter, r *http.Request) {
	d, err := s.steps(r).CheckForUpdate(r.Context())
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.fragment(w, r, "_settings_updates.html", d)
}

// enableUpdates turns the daily check on or off.
func (s *Server) enableUpdates(w http.ResponseWriter, r *http.Request) {
	d, err := s.steps(r).EnableUpdates(r.FormValue("enabled") != "")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.fragment(w, r, "_settings_updates.html", d)
}

// hideUpdate hides the notice until the next daily check.
func (s *Server) hideUpdate(w http.ResponseWriter, r *http.Request) {
	s.answerUpdate(w, r, false)
}

// skipUpdate hides the notice until a later version is out.
func (s *Server) skipUpdate(w http.ResponseWriter, r *http.Request) {
	s.answerUpdate(w, r, true)
}

func (s *Server) answerUpdate(w http.ResponseWriter, r *http.Request, skip bool) {
	if err := s.steps(r).HideUpdate(skip); err != nil {
		http.NotFound(w, r)
		return
	}
	s.fragment(w, r, "_update.html", s.updateNotice())
}
