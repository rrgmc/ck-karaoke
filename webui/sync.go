package webui

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/favorites/qrshare"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// syncData drives the pages that carry a folder between two devices.
//
// Every one of them is about one folder, named in the path. Sync is reachable
// only from inside a folder, which is what removed the questions that made this
// confusing: there is no folder to pick when sending and none to pick when
// receiving, because the folder you are in is the answer to both.
type syncData struct {
	// Folder is the folder being synced, on this device.
	Folder favorites.Folder

	// Sending: this folder's code.
	Code string
	// TooDense marks a folder whose code is valid but larger than a QR can
	// hold, at somewhere over a thousand songs. Left undetected this would be a
	// broken image rather than an explanation, since the text underneath still
	// works perfectly well.
	TooDense bool

	// Scanned is what a read code turned out to hold. Its name is shown so a
	// code from the wrong folder is obvious before anything is merged; it does
	// not decide where the songs go, because being inside a folder already did.
	Scanned qrshare.Folder
	// Raw is that same code verbatim, carried to the merge in a hidden field.
	// Separate from Code, which is this folder's own code on the sending side:
	// the two never appear together, but naming them the same thing invites
	// exactly the mix-up that would send the wrong songs somewhere.
	Raw string

	// Back is where "‹ Back" goes, or empty on a screen with nothing above it.
	// Every sync screen also carries an exit straight to the favorites list,
	// because this runs several screens deep and backing out one at a time is
	// tedious when what you want is simply to be done with it.
	Back string

	// Folders are this device's folders, offered as the target of a folder
	// sent from the other app on this phone. NewName, when set, offers a new
	// folder with the sender's folder name, because no folder here has it.
	Folders []favorites.Folder
	NewName string

	// Result is a merge that happened, and is nil otherwise.
	Result *mergeResult
	// Err is shown above whatever form caused it.
	Err string
}

// Path is the sync root for this folder, which every screen builds on.
func (d syncData) Path() string { return "/favorites/sync/" + strconv.Itoa(d.Folder.ID) }

// mergeResult is what a merge did.
type mergeResult = flows.Merged

// syncFolder resolves the folder every sync screen hangs off, sending anyone
// who arrives with a stale id back to the folder list rather than erroring.
func (s *Server) syncFolder(w http.ResponseWriter, r *http.Request) (favorites.Folder, bool) {
	id, err := strconv.Atoi(r.PathValue("folder"))
	if err != nil {
		s.fail(w, r, errors.New("bad folder id"))
		return favorites.Folder{}, false
	}
	folder, err := s.favs.Folder(r.Context(), id)
	if err != nil {
		http.Redirect(w, r, "/?mode=favorites", http.StatusSeeOther)
		return favorites.Folder{}, false
	}
	return folder, true
}

// syncChoose asks which device this is. Everything after it shows one side of
// the exchange, because the page that showed both described the scheme instead
// of doing anything.
func (s *Server) syncChoose(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	data := syncData{Folder: folder}
	if s.peerApp != "" {
		// The code goes to the other app on this phone, which needs no QR
		// image, so a folder too dense for one can still be sent.
		code, err := s.folderCode(r.Context(), langOf(r), folder)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		data.Code = code.Code
	}
	data.Back = "/?mode=favorites&folder=" + strconv.Itoa(folder.ID)
	s.page(w, r, "sync.html", pageData{Title: langOf(r).T("Sync %s", folder.Name), Sync: data})
}

// syncSend shows this folder's code.
func (s *Server) syncSend(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	data, err := s.folderCode(r.Context(), langOf(r), folder)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data.Back = data.Path()
	s.page(w, r, "sync_code.html", pageData{Title: folder.Name, Sync: data})
}

// syncReceive opens the camera.
func (s *Server) syncReceive(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	data := syncData{Folder: folder}
	data.Back = data.Path()
	s.page(w, r, "sync_receive.html", pageData{Title: langOf(r).T("Receive into %s", folder.Name), Sync: data})
}

// syncScanned shows what was read before anything is written.
//
// The songs are going into the folder this started from, so there is nothing to
// choose here — but the code carries the name of the folder it came from, and
// showing that is how you notice you have scanned the wrong one.
func (s *Server) syncScanned(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	data := syncData{Folder: folder}

	scanned, err := qrshare.Decode(r.FormValue("code"))
	if err != nil {
		data.Err = errorText(langOf(r), err)
		data.Back = data.Path()
		s.page(w, r, "sync_receive.html", pageData{Title: langOf(r).T("Receive into %s", folder.Name), Sync: data})
		return
	}

	data.Scanned, data.Raw = scanned, r.FormValue("code")
	data.Back = data.Path() + "/receive"
	s.page(w, r, "sync_confirm.html", pageData{Title: langOf(r).T("Received"), Sync: data})
}

// syncMerge files the scanned songs into the folder this started from.
//
// There is no redirect after the post: merging is idempotent, so a reload that
// repeats it changes nothing, and showing the outcome directly is worth more
// than protecting against a resubmission that cannot do harm.
func (s *Server) syncMerge(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	s.mergeInto(w, r, folder, r.FormValue("code"),
		"/favorites/sync/"+strconv.Itoa(folder.ID)+"/receive")
}

// mergeInto files the songs of a folder code into folder and shows the result.
// back is where the confirm page's "‹ Back" goes if the merge fails.
func (s *Server) mergeInto(w http.ResponseWriter, r *http.Request, folder favorites.Folder, code, back string) {
	ctx := r.Context()
	data := syncData{Folder: folder, Back: back}

	scanned, err := qrshare.Decode(code)
	if err != nil {
		data.Err = errorText(langOf(r), err)
		data.Back = data.Path()
		s.page(w, r, "sync_receive.html", pageData{Title: langOf(r).T("Receive into %s", folder.Name), Sync: data})
		return
	}
	data.Scanned, data.Raw = scanned, code

	merged, err := s.steps(r).MergeCode(ctx, code, folder.ID)
	if err != nil {
		data.Err = errorText(langOf(r), err)
		s.page(w, r, "sync_confirm.html", pageData{Title: langOf(r).T("Received"), Sync: data})
		return
	}
	s.page(w, r, "sync_done.html", pageData{
		Title: langOf(r).T("Merged"),
		Sync:  syncData{Folder: folder, Result: &merged},
	})
}

// favoritesQR renders one folder's code as a QR image.
func (s *Server) favoritesQR(w http.ResponseWriter, r *http.Request) {
	folder, ok := s.syncFolder(w, r)
	if !ok {
		return
	}
	data, err := s.folderCode(r.Context(), langOf(r), folder)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if data.Code == "" || data.TooDense {
		http.Error(w, "that folder cannot be shown as one code", http.StatusBadRequest)
		return
	}

	c, err := flows.EncodeQR(data.Code)
	if err != nil {
		s.logger.Error("encoding a QR code", "folder", folder.ID, "error", err)
		http.Error(w, "that folder is too large to show as one code", http.StatusBadRequest)
		return
	}
	// Roughly 900 pixels however dense the code turned out, rounded up so that
	// every module is a whole number of pixels.
	//
	// The size is set here rather than left to the page because the browser
	// shows this at around 350 CSS pixels, which on a phone at three device
	// pixels to one is a little over a thousand real ones. A code generated at
	// its natural size would be scaled up tenfold to fill that and read as a
	// blur; one generated far larger would be scaled down, and losing modules to
	// a downscale is worse still.
	//
	// The image is (Size+8)×Scale, not Size×Scale: the library adds the
	// four-module quiet zone the standard requires, and a reader needs it, so
	// the border is part of what has to fit rather than something to trim.
	c.Scale = max(4, (900+quiet(c.Size)-1)/quiet(c.Size))

	w.Header().Set("Content-Type", "image/png")
	// The folder changes as songs are filed, and the URL does not.
	w.Header().Set("Cache-Control", "no-store")
	w.Write(c.PNG())
}

// quiet is a code's width in modules including the quiet zone rsc.io/qr draws
// around it, which is what decides the size of the image it writes.
func quiet(size int) int { return max(size, 1) + 8 }

// folderCode encodes a folder, reporting whether the result is beyond what a QR
// can hold.
func (s *Server) folderCode(ctx context.Context, lang i18n.Lang, folder favorites.Folder) (syncData, error) {
	code, err := s.stepsIn(lang).FolderCode(ctx, folder)
	if err != nil {
		return syncData{}, err
	}
	data := syncData{Folder: folder, Code: code.Code, TooDense: code.TooDense}
	if code.Problem != nil {
		data.Err = code.Problem.Said
	}
	return data, nil
}

// knownSongs reports which of the ids this device's catalogue carries.
func (s *Server) knownSongs(ctx context.Context, ids []int) (map[int]bool, error) {
	return s.stepsIn(i18n.English).KnownSongs(ctx, ids)
}
