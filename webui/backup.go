package webui

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/favorites/xmlbackup"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// maxUpload bounds a restore.
const maxUpload = flows.MaxBackup

// backupData drives the backup pages.
type backupData struct {
	// Folders and Songs are what a backup taken now would contain, shown before
	// taking one so an empty database says so rather than downloading a file
	// with nothing in it. Empty folders are left out of both, because they are
	// left out of the file — there is nothing in one to carry, and a page
	// promising four folders that writes three is worse than one that says
	// three.
	Folders []favorites.Folder
	Songs   int

	// Filename is what the download is called, and what the Android picker
	// offers as the name to save under.
	Filename string

	// Incoming is a backup sent from the other app on this phone, waiting to
	// be confirmed, and is nil otherwise.
	Incoming *xmlbackup.Favorites

	// Result is a restore that happened, and is nil otherwise.
	Result *flows.Restored
	// Back is where "‹ Back" goes, or empty on a screen with nothing above it.
	Back string
	// Err is shown above whatever form caused it.
	Err string
}

// Path is the backup root, which every screen builds on.
func (d backupData) Path() string { return "/favorites/backup" }

// backupChoose asks what you came here to do. Save and restore are two different
// intentions and this never guesses which, the way the sync pages never guess
// which side of an exchange you are on.
func (s *Server) backupChoose(w http.ResponseWriter, r *http.Request) {
	contents, err := s.steps(r).BackupContents(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data := backupData{Filename: contents.Filename, Songs: contents.Songs, Back: "/setup"}
	for _, f := range contents.Folders {
		data.Folders = append(data.Folders, f.Folder)
	}

	s.page(w, r, "backup.html", pageData{Title: langOf(r).T("Backup"), Backup: data})
}

// backupExport writes every folder and every song in it.
//
// The response is an attachment, and that is load-bearing rather than
// decorative: it is the header both app wrappers key off to turn this into a
// file the phone can put somewhere. In an ordinary browser it is what makes the
// page save rather than render.
func (s *Server) backupExport(w http.ResponseWriter, r *http.Request) {
	file, err := s.steps(r).WriteBackup(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.saveFile != nil {
		s.saveNatively(w, file)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file.Name))
	// The favorites change as songs are filed, and the URL does not.
	w.Header().Set("Cache-Control", "no-store")

	if _, err := io.WriteString(w, file.Content); err != nil {
		// Too late for a page: the headers are out and a browser is already
		// writing a file. Logging is the whole of what is left to do, and the
		// truncated file is what tells the user.
		s.logger.Error("writing a favorites backup", "error", err)
		return
	}
	s.logger.Info("wrote a favorites backup", "folders", file.Folders, "songs", file.Songs)
}

// saveNatively hands the backup to the host's save dialog.
//
// The answer is 204 No Content, which leaves the page that asked exactly where
// it was; the outcome arrives as a toast on the event stream that page is still
// listening to.
func (s *Server) saveNatively(w http.ResponseWriter, file flows.BackupFile) {
	path, err := s.saveFile(file.Name, []byte(file.Content))
	switch {
	case err != nil:
		s.logger.Error("saving a favorites backup", "error", err)
		s.notify(toastBad, "The backup could not be saved: %s", err.Error())
	case path == "":
		// Cancelled; nothing to say.
	default:
		s.logger.Info("saved a favorites backup", "path", path,
			"folders", file.Folders, "songs", file.Songs)
		s.notify(toastGood, "Backup saved to %s", path)
	}
	w.WriteHeader(http.StatusNoContent)
}

// backupImport shows the file picker.
func (s *Server) backupImport(w http.ResponseWriter, r *http.Request) {
	data := backupData{Back: "/favorites/backup"}
	s.page(w, r, "backup_import.html", pageData{Title: langOf(r).T("Restore favorites"), Backup: data})
}

// backupRestore files everything in the uploaded file.
//
// There is no confirmation step and no redirect afterwards, for the reason
// syncMerge has neither: the write is add-only and idempotent, so a reload that
// repeats it changes nothing, and showing the outcome directly is worth more
// than guarding against a resubmission that cannot do harm.
func (s *Server) backupRestore(w http.ResponseWriter, r *http.Request) {
	data := backupData{Back: "/favorites/backup"}

	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	file, _, err := r.FormFile("file")
	if err != nil {
		data.Err = uploadError(langOf(r), err)
		s.page(w, r, "backup_import.html", pageData{Title: langOf(r).T("Restore favorites"), Backup: data})
		return
	}
	defer file.Close()

	read, err := xmlbackup.Parse(file)
	if err != nil {
		data.Err = errorText(langOf(r), err)
		s.page(w, r, "backup_import.html", pageData{Title: langOf(r).T("Restore favorites"), Backup: data})
		return
	}

	result, err := s.steps(r).Restore(r.Context(), read)
	if err != nil {
		data.Err = errorText(langOf(r), err)
		s.page(w, r, "backup_import.html", pageData{Title: langOf(r).T("Restore favorites"), Backup: data})
		return
	}

	data.Result = &result
	s.page(w, r, "backup_done.html", pageData{Title: langOf(r).T("Restored"), Backup: data})
}

// uploadError words the two ways picking a file goes wrong, because neither of
// the underlying messages is worth showing to anyone.
func uploadError(lang i18n.Lang, err error) string {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return errorText(lang, flows.ErrBackupTooLarge)
	}
	if errors.Is(err, http.ErrMissingFile) {
		return lang.T("no file was chosen")
	}
	return lang.T("that file could not be read")
}
