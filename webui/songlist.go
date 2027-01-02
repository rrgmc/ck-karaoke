package webui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/rrgmc/ck-karaoke/catalog"
	"github.com/rrgmc/ck-karaoke/flows"
)

// songListState is what the Songs tab shows while there is no song list; see
// flows.SongList for how one arrives.
type songListState struct {
	flows.SongListState
	// CanImport offers the import, which needs somewhere to write the file.
	CanImport bool
	// FromQueue words the page for the queue manager, which is where CK Queue
	// Remote gets its song list, rather than for the device.
	FromQueue bool
	// OffersDemo shows the button that opens the demo.
	OffersDemo bool
}

// cat returns the song list, or nil while there is none.
func (s *Server) cat() *catalog.DB { return s.songs.Load() }

// Catalogue returns the song list, or nil while there is none. The caller
// that assembled the server closes it.
func (s *Server) Catalogue() *catalog.DB { return s.cat() }

// songListChanged tells every open page how far the song list is.
func (s *Server) songListChanged() {
	if db := s.cat(); db != nil {
		s.defaultLan.Store(int64(db.LanTypeNamed(context.Background(), DefaultLanguage)))
	}
	s.publish(eventSongList, "_songlist.html", s.songListNow())
}

// songListNow returns the current state.
func (s *Server) songListNow() songListState {
	return songListState{
		SongListState: s.songs.State(),
		CanImport:     s.songListPath != "",
		FromQueue:     flows.DeviceOf(s.dev) == nil,
		OffersDemo:    s.offersDemo,
	}
}

// SongListFetcher writes the backend's song list to a file; see flows.
type SongListFetcher = flows.SongListFetcher

// FetchSongList fetches the song list, when there is none and nothing is
// fetching it already, and returns at once. The unit backend calls it itself
// when the device session comes up; the queue backend's caller calls it when
// the queue manager is reached.
func (s *Server) FetchSongList() { s.songs.Fetch() }

// songListImportPage offers to import a song list file.
func (s *Server) songListImportPage(w http.ResponseWriter, r *http.Request) {
	if s.cat() != nil || s.songListPath == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.page(w, r, "songlist_import.html", pageData{Title: langOf(r).T("Import a song list")})
}

// songListImport installs an uploaded song list. The file is checked the way
// a download is, written beside the destination, and moved into place only
// once it opens as a song list.
func (s *Server) songListImport(w http.ResponseWriter, r *http.Request) {
	if s.cat() != nil || s.songListPath == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	fail := func(err error) {
		s.page(w, r, "songlist_import.html", pageData{
			Title:    langOf(r).T("Import a song list"),
			SongList: songListState{SongListState: flows.SongListState{Err: err}, CanImport: true},
		})
	}

	r.Body = http.MaxBytesReader(w, r.Body, flows.MaxSongList)
	file, _, err := r.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			fail(flows.ErrSongListTooLarge)
		case errors.Is(err, http.ErrMissingFile):
			fail(flows.ErrNoFile)
		default:
			fail(flows.ErrNotSongList)
		}
		return
	}
	defer file.Close()

	if err := s.songs.Import(file); err != nil {
		fail(err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// songListExport sends the song list as a file, so another installation of
// the app can import it.
func (s *Server) songListExport(w http.ResponseWriter, r *http.Request) {
	path, err := s.steps(r).SongListFile()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	const name = flows.SongListName
	if s.saveFile != nil {
		// 204 leaves the page where it was; the outcome arrives as a toast.
		path, err := s.saveFile(name, data)
		switch {
		case err != nil:
			s.logger.Error("saving the song list", "error", err)
			s.notify(toastBad, "The song list could not be saved: %s", err.Error())
		case path != "":
			s.notify(toastGood, "Song list saved to %s", path)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}
