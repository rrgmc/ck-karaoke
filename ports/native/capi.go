package main

// #include <stdlib.h>
// #include "include/ckcore.h"
import "C"

import "unsafe"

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
