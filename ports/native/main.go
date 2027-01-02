// Command native is the app without a screen as a C library, for the native apps
// on iOS, macOS and Android. It is package session behind four functions, with
// JSON as the message format.
//
// include/ckcore.h is the C API, and README.md describes the messages. Swift
// and Kotlin never see either: internal/cmd/gennative writes their types and
// methods, and the table of steps here, from the Go types.
//
// Nothing calls from Go into Swift or Kotlin. CKNext waits instead.
package main

// #include <stdlib.h>
// #include "include/ckcore.h"
import "C"

import "unsafe"

func main() {}

// text copies a string on entry. The caller may free its own as soon as the
// function returns.
func text(s C.CKText) string { return C.GoString((*C.char)(s)) }

//export CKOpen
func CKOpen(options C.CKText) *C.char { return C.CString(openSession(text(options))) }

//export CKCall
func CKCall(session C.int64_t, step, values C.CKText) *C.char {
	return C.CString(callStep(int64(session), text(step), text(values)))
}

//export CKNext
func CKNext(session C.int64_t) *C.char { return C.CString(nextUpdate(int64(session))) }

//export CKClose
func CKClose(session C.int64_t) *C.char { return C.CString(closeSession(int64(session))) }

//export CKFree
func CKFree(answer *C.char) { C.free(unsafe.Pointer(answer)) }
