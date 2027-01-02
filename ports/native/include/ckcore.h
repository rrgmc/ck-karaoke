// The C API of the Go core, for the native apps. README.md has the messages.
//
// Every string is UTF-8 and ends with a zero byte. A string that the app passes
// belongs to the app, and is copied before the function returns. A string that
// a function returns belongs to the app, which frees it with CKFree.
//
// Every function may be called from any thread. CKOpen, CKCall, CKNext and
// CKClose can wait, so call them on threads that may.

#ifndef CKCORE_H
#define CKCORE_H

#include <stdint.h>

typedef const char *CKText;

// Opens a session with the options as JSON, and answers with its number.
char *CKOpen(CKText options);

// Runs the step of that name with its values as JSON, and answers when it is
// done. A few steps need no session, and take 0.
char *CKCall(int64_t session, CKText step, CKText values);

// Waits until something changed, and answers with that.
char *CKNext(int64_t session);

// Closes a session, and ends its waiting and running calls. Every function may
// still be called with its number.
char *CKClose(int64_t session);

void CKFree(char *answer);

#endif
