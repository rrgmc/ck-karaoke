package webui

import (
	"net/http"

	"github.com/rrgmc/ck-karaoke/updates"
)

// updateNotice is the notice about a newer version, at the top of every page.
type updateNotice struct {
	AppName string
	// Update is nil when there is nothing to tell.
	Update *updates.Update
	// Link is the download for this system, or else the release page.
	Link string
}

// updateSettings drives the Settings page's part about newer versions.
type updateSettings struct {
	Version string
	Enabled bool
	// Checked and Failed report a check the user just asked for.
	Checked, Failed bool
	// Newer is the version that is out, or empty.
	Newer string
}

func (s *Server) updateNotice() updateNotice {
	n := updateNotice{AppName: s.appName}
	if s.updates == nil {
		return n
	}
	if u := s.updates.Available(); u != nil {
		n.Update, n.Link = u, updates.Link(u)
	}
	return n
}

func (s *Server) updateSettings() updateSettings {
	d := updateSettings{Version: s.updates.Version(), Enabled: s.updates.Enabled()}
	if u := s.updates.Available(); u != nil {
		d.Newer = u.Version
	}
	return d
}

// publishUpdate pushes the notice, or its absence, to every open page.
func (s *Server) publishUpdate() {
	s.publish(eventUpdate, "_update.html", s.updateNotice())
}

// checkForUpdate looks for a newer version at once and answers with the
// refreshed Settings part. The notice itself arrives over the event stream.
func (s *Server) checkForUpdate(w http.ResponseWriter, r *http.Request) {
	if s.updates == nil {
		http.NotFound(w, r)
		return
	}
	_, err := s.updates.CheckNow(r.Context())
	d := s.updateSettings()
	d.Checked, d.Failed = true, err != nil
	s.fragment(w, r, "_settings_updates.html", d)
}

// enableUpdates turns the daily check on or off.
func (s *Server) enableUpdates(w http.ResponseWriter, r *http.Request) {
	if s.updates == nil {
		http.NotFound(w, r)
		return
	}
	s.updates.SetEnabled(r.FormValue("enabled") != "")
	s.fragment(w, r, "_settings_updates.html", s.updateSettings())
}

// hideUpdate hides the notice until the next daily check.
func (s *Server) hideUpdate(w http.ResponseWriter, r *http.Request) {
	s.answerUpdate(w, r, (*updates.Checker).Later)
}

// skipUpdate hides the notice until a later version is out.
func (s *Server) skipUpdate(w http.ResponseWriter, r *http.Request) {
	s.answerUpdate(w, r, (*updates.Checker).Skip)
}

func (s *Server) answerUpdate(w http.ResponseWriter, r *http.Request, answer func(*updates.Checker)) {
	if s.updates == nil {
		http.NotFound(w, r)
		return
	}
	answer(s.updates)
	s.fragment(w, r, "_update.html", s.updateNotice())
}
