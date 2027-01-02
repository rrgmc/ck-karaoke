package webui

import (
	"net/http"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// setupData drives the Settings page. Info and Error are the queue manager's
// part, shown only when the backend has a Setup.
type setupData struct {
	Lang i18n.Lang
	Info SetupInfo
	// Error is a message about the last code entered, already translated.
	Error string
}

// settingsData drives the parts of the Settings page every build has.
type settingsData struct {
	// LangChoice is the language picked on this device, or empty for the
	// system's.
	LangChoice i18n.Lang
	flows.Settings
	// NameErr is why the last name was refused, already translated.
	NameErr string
	// OffersDemo shows the button that opens the demo.
	OffersDemo bool
}

// settings returns the state the Settings page shows.
func (s *Server) settings(r *http.Request) settingsData {
	return settingsData{LangChoice: recallLang(r), Settings: s.steps(r).Settings(), OffersDemo: s.offersDemo}
}

func (s *Server) setupPage(w http.ResponseWriter, r *http.Request) {
	lang := langOf(r)
	data := pageData{
		Title:    lang.T("Settings"),
		Settings: s.settings(r),
	}
	if steps := s.steps(r); steps.HasSetup() {
		data.Setup = setupData{Lang: lang, Info: steps.SetupInfo(r.Context())}
	}
	s.page(w, r, "setup.html", data)
}

// setSessionName changes the name the unit shows beside songs queued from here, keeps
// it for the next start, and answers with the refreshed name block.
func (s *Server) setSessionName(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.Settings().HasName {
		http.NotFound(w, r)
		return
	}
	name, said, err := steps.SaveName(r.FormValue("name"))
	data := s.settings(r)
	if err != nil {
		data.NameErr = errorText(langOf(r), err)
		s.fragment(w, r, "_settings_name.html", data)
		return
	}
	data.Name = name
	say(w, said)
	s.fragment(w, r, "_settings_name.html", data)
}

// ReadName returns the session name saved on the Settings page; see
// flows.ReadName.
func ReadName(path string) string { return flows.ReadName(path) }

// enterCode exchanges a code and answers with the refreshed setup block.
func (s *Server) enterCode(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.HasSetup() {
		http.NotFound(w, r)
		return
	}
	data := setupData{Lang: langOf(r)}
	said, err := steps.EnterCode(r.Context(), r.FormValue("code"))
	if err != nil {
		data.Error = errorText(data.Lang, err)
	}
	say(w, said)
	data.Info = steps.SetupInfo(r.Context())
	s.fragment(w, r, "_setup.html", data)
}

// forgetCode drops the code and answers with the refreshed setup block.
func (s *Server) forgetCode(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.HasSetup() {
		http.NotFound(w, r)
		return
	}
	data := setupData{Lang: langOf(r)}
	if err := steps.ForgetCode(); err != nil {
		data.Error = errorText(data.Lang, err)
	}
	data.Info = steps.SetupInfo(r.Context())
	s.fragment(w, r, "_setup.html", data)
}
