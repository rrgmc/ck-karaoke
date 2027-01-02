# Architecture

This document explains how CK Karaoke is put together and records the design
rules that keep it working. The wire protocol itself is in
[PROTOCOL.md](PROTOCOL.md).

## Layers

```
native screens           ports/android  ports/ios  ports/desktop  cmd/ck-karaoke-server
      |                         \           |            |            /
      |                          +----------+-- server --+-----------+
      |                                     |     |
      +--------------- session -------------+   webui
                          |                       |
                          +---------- flows ------+
                                        |
                  unit backend ---------+--------- queue backend (queue/remote)
                       |                |                 |
                    client     catalog, favorites   queue/kmclient
                       |        (+ qrshare, xmlbackup)
                    protocol
```

**Screens sit over the Go core.** A screen is a web page of `webui`, or a native
one in Swift or Kotlin. Neither decides anything about the unit, the song list or
the favorites: what a button does is a step in `flows`, and what runs in the
background is in `session`. A rule or a sentence written in a screen would have
to be written once for each platform.

- `protocol` is the wire format and nothing else. It has two layers: `Frame` is
  the wire form and `Message` the meaning. Receiving goes
  `ParseFrame(bytes, fromDevice)` then `ParseMessage(frame)`; `ParseMessage`
  returns `(nil, nil)` for frames that decode but have no meaning. Sending goes
  the other way: every `Message` has a `Frame()`.
- One `CommandRequest` type covers every command, because commands differ only
  in id and string arguments. Adding a command is one line in
  `protocol/command.go` and, optionally, a typed method on `client.Client`.
- `client` owns one RakNet session. `catalog` is a read-only view of the song
  database the device sends. `favorites` is a separate SQLite file the app owns.
- `flows` holds what the apps do, step by step, without a screen. A step checks
  the input, acts on a `flows.Backend` or the databases, and answers with a plain
  result and the sentence to show. The backend is the unit's long-lived session
  in `flows.Device`, or a CK Queue Manager through `queue/remote`.
- `webui` serves htmx pages and one server-sent event stream. It holds the
  templates, the routes, the cookies and the stream, and calls `flows` for the
  rest.
- `session` is the app without a screen and without a socket. `session.App` is
  the parts: the backend, the databases, the search for the machine and the check
  for newer versions. `session.Session` is a whole app over them for native
  screens, with the preferences, the demo and a stream of updates; see
  [The session of a native app](#the-session-of-a-native-app).
- `server` adds the web pages and the HTTP server to a `session.App`, from a
  `server.Config`.
- `updates` looks for newer versions of an app. `webui`, `queue/manager` and the
  tray app show what it finds; see [Newer versions](#newer-versions).
- `i18n` holds the translations that `flows`, `webui`, `ports/desktop` and the
  native apps use.
- **Dependencies point one way.** `flows` never imports `session`, `webui`,
  `server` or `net/http` handlers, and `session` never imports `webui` or
  `server`.
- **What `flows` and `session` return crosses a border as JSON**, to Swift and
  Kotlin. Results are plain exported structs with `json` tags and enums as
  strings. They hold no functions, channels or template types. An error is a
  `*flows.Error`: a code for the program and a sentence for the person.
- `queue/...` is a second, separate server: the queue manager, which owns the
  unit's queue and serves KaraokeMachine's API. It shares `protocol`, `client`
  and `catalog` and nothing else; see [QUEUE-MANAGER.md](QUEUE-MANAGER.md).

## Two backends, two apps

The same pages drive either the karaoke unit or a CK Queue Manager. They talk
to a `flows.Backend`, never to the unit directly:

- **The unit backend** (`flows.Unit`) adapts `flows.Device`. Of the
  `flows.Capabilities` it sets only `EntryIDs`, because a song id names its
  place in the unit's queue.
- **The queue backend** (`queue/remote.Backend`) uses KaraokeMachine's API
  through `queue/kmclient`. It sets `Requests` and `EntryIDs`, and sets
  `NoMixer` and `NoCutAhead` to hide what the queue manager does not offer.

**Templates read capabilities, never the build.** A tab or a button appears
because the backend can do it. The optional interfaces `flows.Setup`,
`flows.Singer` and `flows.Host` add the Setup, My songs and Host pages; the
unit backend implements none of them. Backend errors arrive as the sentinel
errors in `flows/backend.go`, so `flows/errors.go` words them once.

`server.Config.Backend` picks the backend: `unit`, the default, or `queue`.
It is fixed at build time, so each backend is its own app:

| App | Backend | Android id | iOS target |
|---|---|---|---|
| CK Karaoke | `unit` | `com.rrgmc.ckkaraoke` (flavor `unit`) | `CKKaraoke` |
| CK Queue Remote | `queue` | `com.rrgmc.ckqueueremote` (flavor `queue`) | `CKQueueRemote` |

**CK Queue Remote is a separate app, not a mode.** The unit and the queue
manager are always on the same network. A mode could fall back to the unit
when the queue manager is slow to answer, and a guest could switch to it. Both
would put songs on the unit around the fair queue. The queue build has no code
path that dials the unit.

Each app keeps its own data directory, so favorites stay apart. Both key songs
by the unit's `SongIndex`, so a folder moves between them by QR code or
backup.

On a phone with both apps, favorites also move between them on demand:

- When the other app is installed, the port names it in `server.Config.PeerApp`.
  The sync page then offers **Send to** that app for one folder, and the backup
  page for every folder. The link is `ckpeer:folder?code=<code>` or
  `ckpeer:backup`, and the port handles it.
- A folder travels as its folder code, the same digits a QR code holds. A
  backup travels as the backup file.
- The receiving app shows `/favorites/sync/incoming`, which asks which folder
  to add the songs to, or `/favorites/backup/incoming`, which confirms before
  it adds everything. Both only add, like sync and backup.
- On Android, `ReceiveFavorites` takes the intent, guarded by a signature
  permission that both apps declare. On iOS, each app has a URL scheme
  (`ckkaraoke`, `ckqueueremote`); a backup travels on a named pasteboard,
  which only apps of the same team can read.

Sending does not delete. To have both apps match, send in both directions.

The queue backend:

- **finds the queue manager** at the remembered address first, then by mDNS
  (`_karaokemachine._tcp`). On the phones it sweeps port 8177 on the local
  subnets instead (`remote.SweepNetworks`). On iOS, mDNS from Go needs the
  multicast entitlement. On Android, an app may not list the network
  interfaces, so Go has none to join; the app passes its network's address and
  prefix with `-sweep-net`. It accepts only a server that answers
  `/api/v1/ck/catalog`.
- **downloads the catalogue** from the queue manager as the unit's raw
  `song.db`, only when its SHA-256 differs from the local file, and checks it
  with `catalog.Verify` before moving it into place.
- **keeps its access token** in `access.json` and the singer's seat in
  `singer.json`, beside the catalogue, keyed by the queue manager's id. The
  file holds them because the web view's cookies do not survive every
  reinstall.

Android passes `-backend queue` from `BuildConfig.BACKEND`, and the queue
flavor adds `-sweep` and `-sweep-net`. iOS sets `CKBackend` in each target's
Info.plist, and `Server.swift` passes it to the bridge as `CK_BACKEND`.

## The demo

`demo.Machine` is a third `flows.Backend`: a simulated unit with invented songs,
for people without a unit, and for the App Store's reviewers. CK Queue Remote
does not offer it.

- **It runs beside the real machine, not instead of it.** `session.OpenDemo`
  makes it for both kinds of screens. `server.withDemo` holds
  two `webui.Server`s and picks one for each request by the `ck_demo` cookie, so
  one browser in the demo changes nothing for the others. The real session goes
  on searching meanwhile.
- **Nothing crosses over.** The demo has its own song list and favorites in
  `demo/` beside the favorites database, written anew at the first use of each
  run. Its song list cannot be saved, and favorites sent from the other app
  leave the demo first.
- **It ends with the app.** The cookie holds this run's id, because the web
  views keep session cookies across restarts.
- `Capabilities.Demo` tells the templates to show the demo banner and to leave
  out the YouTube link.

## Translations

The app is in English and Brazilian Portuguese. The web UI answers each request
in the language that best matches its `Accept-Language` header, so it follows
the system language of the phone or computer showing it, through its web view.
A language picked on the favorites folder list overrides that for one device: it
is kept in the `ck_lang` cookie, and choosing "System language" clears it. The
native shells and the desktop dialogs still follow the system.

- **The English text is the key.** Code and templates write the English message
  (`lang.T("Added to %s", name)`, `{{t "Pause"}}`), and `i18n/pt_br.go` maps it
  to Portuguese. A missing translation falls back to English.
- **Templates are parsed once per language.** Each set binds its own `t`, `tn`
  and `th` functions, so no data has to carry the language. `tn` picks a
  singular or plural form; `th` is for a message with its own markup.
- **Pushed updates are rendered per language.** The event stream fans out to
  pages in different languages, so `hub.publish` takes a function and renders it
  once for each language that has a page open.
- **The library stays English.** Its errors are for logs and callers;
  `flows.Fail` gives the ones a user meets a code and a translated sentence.
- **Tests keep the catalogue complete.** `webui/i18n_test.go` extracts every
  literal message from the templates, from the Go code of `webui`, `flows` and
  `ports/desktop`, and from the Swift code of `ports/apple`. It fails on a
  missing or unused translation.
  `i18n/i18n_test.go` checks that each translation keeps its format verbs.
- **The native shells use their platform's own mechanism**: string resources on
  Android, `Localizable.strings` on iOS. On iOS and macOS the bundle has to
  declare `pt-BR` (`CFBundleLocalizations`), because WKWebView builds its
  `Accept-Language` from the languages the bundle declares.

## One place assembles the app, and it is not `main`

`session.OpenApp` opens the databases, picks the backend and sets up the search.
Two callers use it, and every front end goes through one of them:

- **Web pages:** build a `server.Config` and call `server.Run`. The debug CLI
  only parses flags and prints the LAN banner.
- **Native screens:** fill a `session.Options` and call `session.Open`. There is
  no server and no port.

`Config.Ready` reports the listening address and the device address, which no
caller knows in advance because the app ports bind port 0 and the device usually
comes from discovery.

### The session of a native app

- **A step is a method of `Session`.** It answers when it is done. It may be
  called from any thread.
- **`Next` is the one stream of updates.** It blocks until something changed, and
  returns the whole new state of one kind, such as the queue. The session keeps
  only *which* kinds changed and reads the state when `Next` takes it, so an app
  that was frozen gets the present and no backlog. A state that is equal to the
  one told last is not told again.
- **Preferences are in `preferences.json`** in the data folder: the language, a
  typed address, and the place in the song list. The filters last 30 days and the
  row two hours. The buttons *play next* and *play now* are hidden at each start,
  so nobody cuts ahead by mistake. A damaged file is set aside and the app starts
  without it.
- **`Suspend` returns at once, and `WaitSuspended` and `Close` wait** until the
  unit has been told; see [Closing cleanly](#closing-cleanly). A `Resume` after a
  `Suspend` therefore always wins, whatever thread each runs on.
- **The song list tells when the screens start anew.** `SongList.Demo` and
  `SongList.Ready` change with the machine whose songs they are. The screens of a
  native app then drop their rows and read their place again.
- **An app may read a whole list at once**, up to `catalog.MaxPage`. It does so to
  open at the row that somebody left, and reads a page at a time from there.
- **Swift and Kotlin call the steps through `ports/native`**, with types and
  methods that `internal/cmd/gennative` writes from the Go source. See
  [its README](../ports/native/README.md).
- **The demo is a second machine in the same session.** `StartDemo` and
  `StopDemo` switch which one the steps and the updates are about.
- **The queue manager is asked again** for the access level, this phone's songs
  and the evening when something changed, and when a screen that shows them opens
  (`ScreenOpened`), because it tells nobody when its owner changes a level.

## Three ways to host the server

| Port | How the server runs | Why |
|---|---|---|
| Android | `cmd/ck-karaoke-server` shipped as `libckkaraoke.so`, run as a child process | the native library directory is the one place an app may execute a file |
| iOS | `ports/ios/bridge`, a `c-archive` linked into the app, on a goroutine | iOS forbids `fork` and `exec` |
| Desktop | `server.Run` in-process, on a goroutine | nothing to work around |

Any change to how the server starts has to work for all three. The phone ports
and the desktop bind `127.0.0.1:0`, so the page must reload when the server
restarts; the port moves every time.

## The device can be off

Browsing, searching and favorites need no device, so neither `server.Run` nor
`session.Open` waits for one. It opens the song list if there is one, starts the device session, and
is ready at once.

`Config.LastAddrFile` remembers where the device was last found, and the
session starts on that address. With `Config.Addr` empty, `flows.Device`
searches before its first dial and again after every failed dial, because the
unit's address comes from DHCP and can change. A search that finds the unit at
a new address moves the session there and remembers it. A search that finds
nothing keeps the old address, because some networks drop broadcasts while a
direct dial still works. An address given with `Config.Addr` is never searched
for.

With no address at all, the session searches every few seconds and does not
dial. The short pause matters on macOS and iOS: on a first launch the system
blocks local network traffic until the user answers the permission prompt, so
the first searches fail.

### The song list

The song list is the device's own song database (`song.db`). With none, the
Songs tab says that the app is looking for a device, and offers two ways to
get one:

- **Download.** When the device session comes up, the app downloads the
  list over that session (`catalog.Fetch`) and shows the progress. The device
  allows one connection at a time, so the download shares the session rather
  than dialling its own.
- **Import.** The user uploads a `song.db` saved by another installation
  (Settings, Save the song list). The file is checked with
  `catalog.Verify` and `catalog.Open` before it replaces anything.

Either way the list goes from absent to present while the server runs. It is
never replaced afterwards, so handlers read it without a lock.

The queue backend works the same way. `remote.Backend` searches
for the queue manager before each attempt to open the event stream: first the
current address, then mDNS, or a sweep of the local network on the phones.
When the stream opens, a missing song list is downloaded from the queue
manager. A song list that differs from the queue manager's is downloaded
beside the one in use, as `song.db.new`, and installed at the next start. The
one in use stays open while the app runs, and Windows cannot replace an open
file.

`Config.WaitForDevice` and `Config.Searching` are deprecated, and nothing reads
them.

`flows.Device` dials with a timeout (`flows.DialTimeout`). A stale address does
not fail fast: nothing answers, and RakNet's MTU discovery would otherwise wait
forever. The timeout turns that into an ordinary error and the reconnect backoff.

The device's sign that a session is dead is silence: it pushes status about every
1.5 seconds, so `flows.Device` treats 15 seconds without status as a dropped
session and reconnects.

## Closing cleanly

A process that exits without sending RakNet's disconnect notification leaves the
unit holding a connection slot. Three things keep that from happening:

- `client.Client.Close` waits for the notification, which the RakNet library
  sends from a timer about a second after `Close` returns.
- `server.Run` and `session.Session.Close` wait for `flows.Device.Run` to return
  before returning themselves. Cancelling the context only starts the close.
  `Session.WaitSuspended` waits in the same way, so that the phone may freeze the app
  after it.
- `cmd/ck-karaoke-server` ignores `SIGPIPE`. Android stops the server with
  `Process.destroy()`, which sends SIGTERM and immediately closes the server's
  stdout and stderr; Go's default for a write to a closed pipe on fd 1 or 2 is to
  die by `SIGPIPE`. The symptom is exit code 141 instead of 0.

## Mobile lifecycles

**Android** keeps the session in a foreground service. The service never returns
`START_STICKY`: a service the system restarts comes back with the app in the
background, where it may not go foreground, so it would crash and be restarted
forever. Backgrounding the app starts a ten-minute countdown; when it expires
the service stops and takes the server with it. Stopping the service is the
suspend; Android needs no other control channel.

**iOS** has no foreground service. `AppDelegate` asks for background time and,
when it runs out, calls `flows.Device.Suspend` through the bridge, which closes
the session cleanly. Returning calls `Resume`. `webui/static/resume.js`
(`window.ckResume`) rebuilds the page's event stream after a suspension
without reloading, so the reader keeps their place in a long list.

**iOS discovers by unicast sweep**, not broadcast, because broadcast there needs
an entitlement Apple grants only on request. `client.Sweep` pings every host on
the local subnets, nearest first. Everything else uses `client.Discover`.

## Identities and names

Every program generates its own identity with `protocol.NewIdentity()`. Two
sessions with one UUID displace each other silently.

The device records who queued each song using the **session's** name, so one
server is one name. The debug CLI and the desktop use the host name; the phone
ports use the device model. Per-person attribution would need a session per
person.

## Favorites

Favorites are folders of song ids in their own SQLite file. Deleting the song
catalogue (for example with `-refresh-db`) never touches them.

**Sharing is a union, and that is the design.** Two phones cannot reach each
other's servers, so a folder travels as a QR code (`favorites/qrshare`) and
`favorites.DB.AddSongs`, an insert-or-ignore, is the only write. Merging is
therefore commutative and idempotent: no tombstones, no clocks, no conflicts,
and reading the same code twice changes nothing. Do not add a delete path to
make it "two-way"; the guarantee that sharing never loses anything is the
feature.

The QR payload is decimal digits only, because QR's numeric mode costs 3⅓ bits a
character against 8 for byte mode and the encoder uses one mode for the whole
string. The folder name travels as three digits per UTF-8 byte. A header fixes
the length and a mod-97 check digit catches the rest, so a partial scan fails
instead of importing half a folder. About 1,100 songs is where a folder
outgrows any QR code; past that the page offers the code as text.

**Backup is separate** (`favorites/xmlbackup`, `/favorites/backup`): the whole
database as one XML file, also add-only. Neither replaces the other: a QR code
cannot carry a large database, and a file is no use for handing one folder to
the person next to you. Both meet only at `favorites.DB.EnsureFolder` and
`AddSongs`. Unknown song ids are kept on export and dropped on import, so a
folder never claims more songs than it can list.

Sharing is reachable only from inside a folder, so its screen never asks which
folder. Backup covers every folder and is reachable from the Settings page.

## Camera, downloads and file pickers

The QR scanner decodes in the page: `webui/static/scan.js` drives
`getUserMedia` into a canvas and hands frames to a vendored `jsQR`.
`BarcodeDetector` is not in WebKit. The camera is never required; "Can't scan
it?" accepts a typed code.

Each wrapper has to open these up:

- **Android** grants `RESOURCE_VIDEO_CAPTURE` from its `WebChromeClient` after
  the system camera prompt. An unanswered permission request hangs
  `getUserMedia` forever, so every path answers.
- **iOS** grants the camera from its `WKUIDelegate`, only for a `127.0.0.1`
  origin, and declares `NSCameraUsageDescription`. Without the delegate WebKit
  asks again on every `getUserMedia` call.

The backup export is an ordinary loopback navigation answered with
`Content-Disposition: attachment`. Android's `DownloadListener` turns that into
`ACTION_CREATE_DOCUMENT`; iOS turns it into a `WKDownload` and a share sheet.
Do not change the export into a `blob:` URL: neither web view can save one. On
iOS, a download cancels its navigation and WebKit may report error 102, which
the app would otherwise read as the server dying; both failure callbacks filter
it.

The desktop port sets `server.Config.SaveFile` instead, so the export goes
through the system's Save dialog and answers `204 No Content`.

Importing needs no native code on iOS. The file input accepts `.xml`,
`text/xml` and `application/xml` together, because Android's picker filters on
MIME type and iOS maps the list to UTTypes.

## Newer versions

`updates.Checker` tells when a newer release is out. It runs the
[`updatecheck`](https://github.com/RangelReale/personal-ai-shared/tree/master/go/updatecheck)
module of `personal-ai-shared`, which other apps share, and keeps its state in
`updates.json` beside the favorites, or in the queue manager's data directory.
It only notifies: the system's browser downloads the file.

- **One manifest per app.** A release holds three apps, and a manifest has one
  download per platform. `.github/update-manifests.sh` attaches `update.json`
  (CK Karaoke), `update-ck-queue-remote.json` and
  `update-ck-queue-manager.json`. Installed apps read these names from the latest
  release, so they must not change.
- **A port turns it on** with `server.Config.UpdateCheck`. The demo never checks.
- **Builds for a store leave the check out**, which switching it off would not do.
  Google Play forbids an app it distributes to
  [update itself](https://support.google.com/googleplay/android-developer/answer/16559646)
  in another way, and the App Store forbids
  [dormant features](https://developer.apple.com/app-store/review/guidelines/).
  The iOS apps never have it, and `ports/android/build.sh bundle` builds the Google
  Play bundles with the tag `store`. `updates.Included` tells which build it is. The
  App Store's [encryption declaration](../ports/ios/app-store/france/README.md)
  also says that the app opens no TLS connection, and the check would open one.
- **Android passes its DNS servers** (`-dns`). Go built without cgo reads them
  from `/etc/resolv.conf`, which Android does not have.

To try it, set `CK_UPDATE_URL` to a manifest of your own, as a URL or a
`file://` URL:

```bash
CK_UPDATE_URL=file:///tmp/update.json go run ./cmd/ck-karaoke-server -update-check
```

## Time zones on the phones

Go's `time.Local` is UTC on Android and iOS, and neither reads `TZ`. Both
wrappers pass `CK_TZ` (the zone name) and `CK_TZ_OFFSET` (seconds east of UTC);
`session.LocalZone` builds a fixed zone from them and `server.Run` assigns
`time.Local`. `session.Options` has fields for both. The offset does the work, because neither platform gives Go a
zoneinfo database. On iOS the bridge reads them with `C.getenv`, because the Go
runtime copied the environment before any Swift ran.

## The song database download

The catalogue arrives in chunks whose header length varies. `catalog.Reassembler`
finds the boundaries from the SQLite header instead of a fixed offset, and
`catalog.Fetch` writes to a temporary file and moves it into place only after
`catalog.Verify` passes. A misassembled file opens and lists every song, so
only the integrity check catches it. See PROTOCOL.md, section 8.
