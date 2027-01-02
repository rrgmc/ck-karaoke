package webui

import (
	"net/http"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// caps is the backend's capabilities, or the unit's when there is no backend.
func (s *Server) caps() Capabilities { return s.stepsIn(i18n.English).Caps() }

// entryAction moves or removes one queue entry and answers with the queue.
func (s *Server) entryAction(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if err := steps.EntryAction(r.Context(), r.PathValue("action"), r.PathValue("entry")); err != nil {
		withToast(w, toastBad, errorText(langOf(r), err))
	}
	s.fragment(w, r, "_queue.html", steps.Queue(r.Context()))
}

// mineData drives the My songs page.
type mineData struct {
	Lang i18n.Lang
	Me   Me
	// Requests are Me.Requests joined with the catalogue.
	Requests []mineRequest
	// Error is a message about the last action, already translated.
	Error string
}

type mineRequest = flows.MySongRequest

func (s *Server) mineData(r *http.Request) mineData {
	d := mineData{Lang: langOf(r)}
	mine, err := s.steps(r).MySongs(r.Context())
	if err != nil {
		d.Me.Err = err
		return d
	}
	d.Me = Me{Name: mine.Name, Accepting: mine.Accepting}
	if mine.Problem != nil {
		d.Me.Err = mine.Problem
	}
	d.Requests = mine.Requests
	return d
}

func (s *Server) minePage(w http.ResponseWriter, r *http.Request) {
	if !s.steps(r).HasSinger() {
		http.NotFound(w, r)
		return
	}
	s.page(w, r, "mine.html", pageData{Title: langOf(r).T("My songs"), Mine: s.mineData(r)})
}

func (s *Server) mineFragment(w http.ResponseWriter, r *http.Request) {
	if !s.steps(r).HasSinger() {
		http.NotFound(w, r)
		return
	}
	s.fragment(w, r, "_mine.html", s.mineData(r))
}

// setName names this phone's singer and answers with the refreshed block.
func (s *Server) setName(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.HasSinger() {
		http.NotFound(w, r)
		return
	}
	said, err := steps.NameSinger(r.Context(), r.FormValue("name"))
	say(w, said)
	s.mineAfter(w, r, err)
}

// withdraw takes back one request and answers with the refreshed block.
func (s *Server) withdraw(w http.ResponseWriter, r *http.Request) {
	steps := s.steps(r)
	if !steps.HasSinger() {
		http.NotFound(w, r)
		return
	}
	s.mineAfter(w, r, steps.Withdraw(r.Context(), r.PathValue("id")))
}

// mineAfter answers with the refreshed block, and with what went wrong in the
// action before it.
func (s *Server) mineAfter(w http.ResponseWriter, r *http.Request, err error) {
	d := s.mineData(r)
	if err != nil {
		d.Error = errorText(d.Lang, err)
	}
	s.fragment(w, r, "_mine.html", d)
}
