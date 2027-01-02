# The Go core for the native apps

The package [`session`](../../session) is the whole app without a screen. This one puts it behind four C functions,
so that Swift and Kotlin can call it. The [Apple](../apple/README.md) and [Android](../android-native/README.md) apps
link it as a library.

**Screens never use the C functions.** They call generated methods with the types of their own language:

```swift
let session = try await Session.open(.thisDevice(backend: .unit, folder: folder))
let page = try await session.browse(request: BrowseRequest(mode: .songs, text: "moon"))
for await update in session.updates { … }
```

```kotlin
val session = Session.open(thisDevice(context, Backend.UNIT))
val page = session.browse(BrowseRequest(mode = Mode.SONGS, text = "moon"))
session.updates.collect { update -> … }
```

| Where | What |
|---|---|
| `include/ckcore.h` | the C functions, by hand; Go does not compile when it says something else |
| `core.go` | the sessions by their numbers, the messages and the errors |
| `steps.go` | the table of steps, which `gennative` writes |
| `log*.go` | the log: stderr on Apple's systems, logcat with the tag `ckcore` on Android |
| `build.sh` | builds the library for one target |

## Adding a step or a field

1. Write the method on `session.Session`, or the field in a type of `session` or `flows`, with its comment.
2. Run `task native:generate`. It writes the step into `steps.go`, and the types and methods into
   `ports/apple/Core/Sources/CKCore/Generated` and the `core` package of `ports/android-native`.

Every exported method is a step, except `Next` and `Close`. Its parameters are strings, whole numbers, booleans, or
types of these packages, and it has at most one result and an error. A string type with constants becomes an enum,
which keeps a value that it does not know. A method without a context and without an error must answer at once: the
apps call it from the main thread.

## The messages

| Function | Takes | Answers |
|---|---|---|
| `CKOpen` | `session.Options` | `{"value": {"session": 1}}` |
| `CKCall` | the session, the name of a step, and its values by name: `{"request": {"mode": "songs"}}` | `{"value": …}`, or `{}` for a step without a result |
| `CKNext` | the session | the next `session.Update`. It waits for one |
| `CKClose` | the session | `{}` when everything is closed |

Anything that fails answers `{"error": {"code": "offline", "said": "…"}}` with a code of `flows.Code` and a sentence to
show. Four codes are of this package: `bad-input`, `unknown-step`, `canceled`, and `internal` for a panic inside a
step.

- **Every answer is freed with `CKFree`.** A string that goes in is copied before the function returns.
- **Go never calls the app.** An update is asked for, on a thread that may wait.
- **`CKClose` ends the waiting `CKNext` and every running call** with the code `closed`. So does every later call.
- **The step `stopWaiting` ends one `CKNext`** with the code `canceled`: the one that waits, or else the next one.
- `wordsFor` needs no session and takes the number 0.
- A list that Go never made is `null`. The apps read it as an empty one.

## Building

```bash
ports/apple/core.sh                     # the framework for iOS, its simulator and macOS
ports/native/build.sh android <file>    # the library for Android, with ANDROID_NDK_HOME set
```

The builds of the apps do this by themselves. `build.sh` keeps a stamp beside the library, from the sources, the
versions and the compiler, and does nothing when none of them changed.

The log leaves out addresses. `verbose` in the options puts them in, with the details of each step.
