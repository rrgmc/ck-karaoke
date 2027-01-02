package flows

import (
	"errors"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/favorites"
	"github.com/rrgmc/ck-karaoke/favorites/qrshare"
	"github.com/rrgmc/ck-karaoke/favorites/xmlbackup"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Code names a kind of failure, for an app that reacts to it.
type Code string

const (
	// CodeFailed is a failure with no code of its own. Its sentence is the
	// error itself.
	CodeFailed Code = "failed"

	CodeOffline          Code = "offline"
	CodeNoDevice         Code = "no-device"
	CodeNoQueueManager   Code = "no-queue-manager"
	CodeBusy             Code = "busy"
	CodeNotPlaying       Code = "not-playing"
	CodeQueueManager     Code = "queue-manager"
	CodeAway             Code = "away"
	CodeNeedsCode        Code = "needs-code"
	CodeNameRequired     Code = "name-required"
	CodeRequestsClosed   Code = "requests-closed"
	CodeWrongCode        Code = "wrong-code"
	CodeUnsupported      Code = "unsupported"
	CodeFolderNoName     Code = "folder-no-name"
	CodeFolderDuplicate  Code = "folder-duplicate"
	CodeLastFolder       Code = "last-folder"
	CodeNoFolder         Code = "no-folder"
	CodeBadShareCode     Code = "bad-share-code"
	CodeDamagedCode      Code = "damaged-share-code"
	CodeNothingToShare   Code = "nothing-to-share"
	CodeFolderTooLarge   Code = "folder-too-large"
	CodeBadBackup        Code = "bad-backup"
	CodeNewerBackup      Code = "newer-backup"
	CodeEmptyBackup      Code = "empty-backup"
	CodeBackupTooLarge   Code = "backup-too-large"
	CodeNothingIncoming  Code = "nothing-incoming"
	CodeNoSongList       Code = "no-song-list"
	CodeSongListDownload Code = "song-list-download"
	CodeSongListTooLarge Code = "song-list-too-large"
	CodeNotSongList      Code = "not-a-song-list"
	CodeNoFile           Code = "no-file"
	CodeNameEmpty        Code = "name-empty"
	CodeCodeEmpty        Code = "code-empty"
	CodeBadAddress       Code = "bad-address"
	CodeClosed           Code = "closed"

	// These come from package ports/native, which Swift and Kotlin call.
	// CodeBadInput and CodeUnknownStep are faults of the app, and CodeInternal is
	// one inside a step. CodeCanceled ends a wait that the app gave up.
	CodeBadInput    Code = "bad-input"
	CodeUnknownStep Code = "unknown-step"
	CodeInternal    Code = "internal"
	CodeCanceled    Code = "canceled"
)

// Error is a failure as an app gets it: a code to act on and the sentence to
// show.
type Error struct {
	Code Code   `json:"code"`
	Said string `json:"said"`

	err error
}

// Error is the cause's own text, for logs. Said is for the screen.
func (e *Error) Error() string {
	if e.err == nil {
		return e.Said
	}
	return e.err.Error()
}

// Unwrap is the cause.
func (e *Error) Unwrap() error { return e.err }

// knownErrors pairs the library errors a user can meet with their code and
// with what to tell them. The library words its errors in English for logs and
// callers; this is where they become the app's language.
var knownErrors = []struct {
	err  error
	code Code
	msg  string
}{
	{ErrOffline, CodeOffline, "The device is offline."},
	{ErrNoDevice, CodeNoDevice, "No karaoke device has been found yet."},
	{ErrNoQueueManager, CodeNoQueueManager, "No queue manager has been found yet."},
	{client.ErrBusy, CodeBusy, "The device is not accepting connections."},
	{client.ErrNotPlaying, CodeNotPlaying, "The queue can be reordered only while a song plays."},
	{ErrQueueManager, CodeQueueManager, "The queue manager is not answering."},
	{ErrAway, CodeAway, "The karaoke machine is not connected to the queue manager."},
	{ErrNeedsCode, CodeNeedsCode, "This needs an access code. Enter one on the Setup page."},
	{ErrNameRequired, CodeNameRequired, "Give your name on My songs first."},
	{ErrRequestsClosed, CodeRequestsClosed, "The host has paused requests for now."},
	{ErrWrongCode, CodeWrongCode, "That code does not open anything. Check it and try again."},
	{ErrUnsupported, CodeUnsupported, "This is not available here."},
	{ErrNothingIncoming, CodeNothingIncoming, "Nothing was received, or it was already added."},
	{ErrNoSongList, CodeNoSongList, "There is no song list yet."},
	{ErrSongListDownload, CodeSongListDownload, "The song list could not be downloaded. It will be tried again on the next connection."},
	{ErrSongListTooLarge, CodeSongListTooLarge, "That file is too large to be a song list."},
	{ErrNotSongList, CodeNotSongList, "That file is not a song list from a karaoke device."},
	{ErrNoFile, CodeNoFile, "No file was chosen."},
	{ErrNameEmpty, CodeNameEmpty, "Type a name first."},
	{ErrCodeEmpty, CodeCodeEmpty, "Type the code first."},
	{ErrBadAddress, CodeBadAddress, "That is not an address."},
	{ErrClosed, CodeClosed, "The app is closing."},
	{favorites.ErrNoName, CodeFolderNoName, "A folder needs a name."},
	{favorites.ErrDuplicateName, CodeFolderDuplicate, "A folder with that name already exists."},
	{favorites.ErrLastFolder, CodeLastFolder, "This is the only folder left, so it cannot be deleted."},
	{favorites.ErrNoFolder, CodeNoFolder, "That folder no longer exists."},
	{qrshare.ErrFormat, CodeBadShareCode, "This does not look like a favorites code."},
	{qrshare.ErrChecksum, CodeDamagedCode, "This code is damaged. Scan or copy it again."},
	{qrshare.ErrEmpty, CodeNothingToShare, "There are no songs to share."},
	{qrshare.ErrTooLarge, CodeFolderTooLarge, "This folder is too large to share as one code."},
	{xmlbackup.ErrFormat, CodeBadBackup, "This does not look like a favorites file."},
	{xmlbackup.ErrVersion, CodeNewerBackup, "This file was made by a newer version of the app."},
	{xmlbackup.ErrEmpty, CodeEmptyBackup, "There are no songs in this file."},
}

// Fail words an error in a language. It returns nil for a nil error, and an
// *Error as it is.
//
// A known error gets its translated sentence. Anything else is shown as it is,
// since that is more use to someone reporting a problem than a vague
// translation would be.
func Fail(lang i18n.Lang, err error) *Error {
	if err == nil {
		return nil
	}
	var done *Error
	if errors.As(err, &done) {
		return done
	}
	// Its sentence has a number in it.
	if errors.Is(err, ErrBackupTooLarge) {
		return &Error{Code: CodeBackupTooLarge, err: err,
			Said: lang.T("that file is larger than %d MB, so it is not a favorites backup", MaxBackup>>20)}
	}
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			return &Error{Code: k.code, Said: lang.T(k.msg), err: err}
		}
	}
	return &Error{Code: CodeFailed, Said: err.Error(), err: err}
}

// fail is Fail as the error a step returns.
func (f Flows) fail(err error) error {
	if err == nil {
		return nil
	}
	return Fail(f.Lang, err)
}

// ErrorText is the sentence Fail would show.
func ErrorText(lang i18n.Lang, err error) string { return Fail(lang, err).Said }

// ErrorMessages are the English sentences of the known errors, each a key of
// package i18n.
func ErrorMessages() []string {
	out := make([]string, len(knownErrors))
	for i, k := range knownErrors {
		out[i] = k.msg
	}
	return out
}
