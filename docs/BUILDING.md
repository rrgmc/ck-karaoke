# Building CK Karaoke

This document is for developers. For installing and using the apps, see the
[README](../README.md). For using the Go packages in your own program, see
[LIBRARY.md](LIBRARY.md).

Every version of CK Karaoke is the same web UI served by the same Go server,
wrapped in a native app.

## Repository layout

```
protocol/              wire format: frames, field lists, commands, messages
client/                RakNet session to the device, discovery, database download
catalog/               the device's song database: reassembly, verification, search
favorites/             favorites folders (SQLite)
  qrshare/             one folder as a numeric QR code
  xmlbackup/           every folder as an XML backup file
flows/                 what each button does, and every sentence, without a screen
session/               a whole app without a socket, for native screens and for server
webui/                 the web UI: handlers, templates, static assets, event stream
i18n/                  translations: language matching and the pt-BR catalogue
demo/                  a simulated unit with invented songs, for trying the app
server/                the web pages over the parts of session, from a Config
cmd/ck-karaoke-server/ debug server for the command line (also the Android binary)
updates/               the check for newer versions of the apps
queue/                 the queue manager: fair queue, unit feeder, KaraokeMachine API, assembly
cmd/ck-queue-manager/  the queue manager for the command line
ports/android/         Android app (Kotlin)
ports/ios/             iOS app (Swift) and its Go bridge
ports/desktop/         Windows, macOS and Linux app (Wails v2, separate Go module)
ports/queue-desktop/   the queue manager in the system tray (separate Go module)
assets/icon/           the icon as SVG (generated)
internal/fakeunit/     a small unit on the loopback, for tests
internal/cmd/fakeunit/ the same unit as a command, for an app in an emulator
internal/appicon/      the app icon: shapes, colors and drawing
internal/cmd/genicon/  writes the icon files of every port but the native apps
internal/cmd/gennative/ writes the native apps' icons, colors, and types and methods of the Go core
ports/native/          the Go core behind a C API, for the native apps
ports/apple/           native iOS and macOS apps (SwiftUI), on trial
ports/android-native/  native Android apps (Kotlin and Compose): the shared pieces so far
site/                  the project page on GitHub Pages
docs/                  protocol specification, architecture notes, this file
```

## Running the debug server

The quickest way to try it is the command-line server. It serves the UI at
once, finds the unit by broadcast in the background, and downloads the song
list the first time it connects:

```bash
go run ./cmd/ck-karaoke-server
```

Then open the printed URL on any phone or computer on the same network.

| Flag | Meaning |
|---|---|
| `-backend` | `unit` (the default) drives the karaoke unit; `queue` drives a CK Queue Manager, as CK Queue Remote does |
| `-sweep` | with `-backend queue`, find the queue manager by port 8177, as the phone apps do, instead of by mDNS |
| `-sweep-net` | with `-sweep`, the networks to walk, comma-separated, each this machine's address and prefix such as `192.168.1.20/24`; this machine's interfaces if empty |
| `-addr` | device address, or the queue manager's with `-backend queue`; found on the network if empty |
| `-listen` | address to serve on (default `:8080`) |
| `-data` | directory for the databases (default `data/` beside the binary, or `data-queue/` with `-backend queue`) |
| `-catalog`, `-favorites` | database files, overriding `-data` |
| `-refresh-db` | download the song list again |
| `-name` | name the unit shows beside songs queued here (default: host name) |
| `-discover-timeout` | how long to listen for a unit (default 3s) |
| `-allow-folder-delete` | allow deleting favorites folders |
| `-peer-app` | name of the other app on the phone; the favorites pages then offer to send to it (set by the Android app) |
| `-v` | verbose logging, including every request |

The server is unauthenticated. Bind it to a trusted network only.

## Building the apps

| Platform | Command | Details |
|---|---|---|
| Android | `./ports/android/build.sh [debug\|release\|bundle] [unit\|queue]` | [ports/android/README.md](../ports/android/README.md) |
| Android, native (no screens yet) | `./ports/android-native/build.sh [debug\|release\|check] [unit\|queue]` | [ports/android-native/README.md](../ports/android-native/README.md) |
| iOS | `./ports/ios/build.sh` (on a Mac) | [ports/ios/README.md](../ports/ios/README.md) |
| iOS and macOS, native (on trial) | `./ports/apple/build.sh` (on a Mac) | [ports/apple/README.md](../ports/apple/README.md) |
| Windows, macOS, Linux | `cd ports/desktop && wails build` | [ports/desktop/README.md](../ports/desktop/README.md) |

The app ports bind the server to `127.0.0.1` only, so nothing else on the
network can drive the unit through them.

## Development

The [Taskfile](../Taskfile.yml) holds the common commands; it needs
[go-task](https://taskfile.dev). `task --list` shows them all, for example:

```bash
task check            # gofmt check, vet (library and desktop) and tests
task server -- -v     # the debug server
task android:install  # build CK Karaoke's debug APK and install it over adb
task desktop:package  # package the desktop app into dist/ like a release
task queue-desktop:package  # package the queue manager's tray app the same way
```

Without go-task, the plain commands are:

```bash
go build ./... && go vet ./... && go test ./...
```

All tests are hermetic: no device and no external data are needed. The desktop
port is a separate module; build and vet it from `ports/desktop` with
`-tags desktop,production`.

The icon is drawn by `internal/appicon`. After changing the design there, write
the rasters, the SVG, the Android drawables and the Windows resources again:

```bash
go run ./internal/cmd/genicon
go run ./internal/cmd/gennative
(cd ports/queue-desktop && go generate .)
```

### The Go core of the native apps

The native apps call the package `session` through `ports/native`, a C library
with JSON messages. `internal/cmd/gennative` reads the Go source and writes the
Swift and Kotlin types and methods, and the table of steps of `ports/native`.
After a change of an exported method or type of `session` or `flows`, run
`task native:generate` and commit what it wrote. [ports/native/README.md](../ports/native/README.md)
says how a step is added and what the messages look like.

Each app's build script builds the library first, and skips it while no Go code
changed:

| For | Script | Result |
|---|---|---|
| iOS, its simulator and macOS | `ports/apple/core.sh` | `ports/apple/Core/Frameworks/CKCoreC.xcframework` |
| Android on arm64, with memory pages of 16 KB | the Gradle task `buildCore` | `libckcore.so` in the APK |

`ports/apple/core.sh --test` runs the Swift tests of the library on the Mac. The
Kotlin ones need a device or an emulator: `ports/android-native/device.sh test`.

### Icons and colors of the native apps

`internal/cmd/gennative` writes the icons, the colors and the app icons of the
native apps. The output is committed, because neither Xcode nor Gradle runs the
command. Never edit a generated file. Change its source and run
`task native:generate`:

| To change | Edit |
|---|---|
| an icon | `webui/templates/_icon.html`, or `_rows.html` for the folder |
| a color | `internal/cmd/gennative/colors.go`, and `webui/static/app.css` for a light value that comes from there |
| an app icon | `internal/appicon`; also run `go run ./internal/cmd/genicon`, for the other ports |

`task native:check` fails when a committed file is out of date. CI runs the same
check. A test fails when two colors that stand on each other have too little
contrast: 4.5 to 1 for words, and 3 to 1 for marks and controls.

The two apps use the same names for icons and colors. What differs is the accent
(`action` and its variants) and the app icon, and each build takes its own:

| | Both apps | CK Karaoke | CK Queue Remote |
|---|---|---|---|
| Xcode target | `ports/apple/Shared/Assets.xcassets` | `ports/apple/CKKaraoke/App.xcassets` | `ports/apple/CKQueueRemote/App.xcassets` |
| Gradle source set in `ports/android-native/app/src` | `main` | `unit` | `queue` |

- **An Xcode target lists the shared catalog and one of the other two**, never
  both. The app icon is called `AppIcon` in each, for iOS and for macOS. A trial
  app lists the catalog of the app that it stands for.
- **A Gradle flavor needs no setting.** `Palette` is in `main`, and each flavor
  has its own `LightPalette` and `DarkPalette`. The icons are `R.drawable.ic_*`.

## Continuous integration and releases

[CI](../.github/workflows/ci.yml) runs in tiers, so that a pull request builds
only what it can break. It produces no downloads.

| Job | On a pull request | On a full run |
|---|---|---|
| Go tests | on Linux; on Windows or macOS too when a file only that system compiles changes | Linux, Windows and macOS |
| Android app | when the library or `ports/android` changes | yes |
| Native Android apps with the Go core, unit tests and lint | when `ports/android-native` or `i18n/pt_br.go` changes | yes |
| iOS app, for the simulator | when `ports/ios` changes | yes |
| Native Apple apps with the Go core, its Swift tests, and the unit tests that need no simulator | when `ports/apple` changes | yes |
| Desktop app | when `ports/desktop` changes | Linux, Windows and macOS |
| Queue manager's tray app | when `ports/queue-desktop` changes | Linux, Windows and macOS |

These are full runs: a push to `master` that changes the library, a release tag,
and a pull request that changes a workflow or the root `go.mod`, or that has the
label `ci:full`. Add that label to a change that could break another platform;
without it, such a break shows on `master` after the merge. To run everything on
a branch by hand, use `gh workflow run ci.yml --ref <branch>`.

The macOS and iOS jobs, of CI and of a release, run on GitHub's `xcode-27` image:
macOS 27 on Apple silicon, with Xcode 27.

The `changes` job decides what runs, from the path lists at the top of the
workflow. Update them when you add a folder, a port or a platform's own file.
Documentation, the [project page](#project-page) and a change of
`version/VERSION` alone build nothing.

Branch protection on `master` requires one check, `CI passed`, before a pull
request merges. The last CI job reports it, and it passes when every other job
passed or was skipped.

### Changelog

A change that people who use the apps would notice adds a file to
[changelog.d/](../changelog.d/README.md), never an edit to
[CHANGELOG.md](../CHANGELOG.md). A release moves those files into a
`## [1.2.3] - YYYY-MM-DD` section of `CHANGELOG.md` and deletes them. CI checks
the names and content of the files, but does not require one.

### Releases

The version lives in [version/VERSION](../version/VERSION). The Go binaries
embed it (package `version`; `ck-karaoke-server -version` prints it), and the
Android, iOS and desktop builds take their version from it. The Android version
code and the iOS build number are `MAJOR×10000 + MINOR×100 + PATCH`.

Binaries are built only for a release. To make one, set the new version in
`version/VERSION`, move the changelog files into `CHANGELOG.md`, merge both into
`master` through a pull request (`master` refuses direct pushes), then tag the
merged commit and push the tag. The tag
starts the [release workflow](../.github/workflows/release.yml), which checks
that it matches `version/VERSION`, runs CI, then publishes a GitHub release with
the Android APK and App Bundle of both apps, the Windows installer and the macOS
disk image of both apps, the Linux `.deb` package of CK Karaoke, an unsigned iOS
IPA of both apps, the queue manager's tray app for Windows (installer),
macOS (disk image, signed and notarized like the app) and Linux (`.deb`), and
a `SHA256SUMS.txt`. It also attaches one manifest per application, made by
[.github/update-manifests.sh](../.github/update-manifests.sh), which tells the
installed apps about the version; see
[Newer versions](ARCHITECTURE.md#newer-versions). The release notes start with one download table per
application, made by [.github/release-notes.sh](../.github/release-notes.sh);
a build that stops producing a file the tables name fails the release. The
version's section of `CHANGELOG.md` follows, or the notes GitHub generates when
there is none, as for a pre-release.

```bash
git tag v1.2.3
git push origin v1.2.3
```

The version must be `MAJOR.MINOR.PATCH`, with minor and patch below 100; a
suffix such as `1.2.3-rc1` publishes a pre-release.

The App Bundle (`.aab`) is the file to upload to Google Play; see
[ports/android/README.md](../ports/android/README.md#google-play). The APK and
the bundle are signed with the release key from these repository secrets:

| Secret | Value |
|---|---|
| `ANDROID_KEYSTORE_BASE64` | the keystore file, base64-encoded |
| `ANDROID_KEYSTORE_PASSWORD` | the keystore password |
| `ANDROID_KEY_ALIAS` | the key alias |
| `ANDROID_KEY_PASSWORD` | the key password |

Without them the APK is signed with a throwaway debug key, and the next
release will not install over it.

The macOS disk image is signed with a Developer ID certificate and notarized by
Apple, so macOS opens it without a warning. Notarization means Apple scans the
app and records that it is safe to run. It uses these secrets:

| Secret | Value |
|---|---|
| `MACOS_CERTIFICATE_BASE64` | the Developer ID Application certificate and its private key, as a `.p12` file, base64-encoded |
| `MACOS_CERTIFICATE_PASSWORD` | the password of the `.p12` file |
| `MACOS_NOTARY_APPLE_ID` | the Apple ID of the developer account |
| `MACOS_NOTARY_PASSWORD` | an app-specific password for that Apple ID |
| `MACOS_NOTARY_TEAM_ID` | the team ID, `5XV6P36QZR` |

To create them:

1. In Keychain Access, open **My Certificates**, select the
   "Developer ID Application" certificate, and choose **File**, **Export
   Items**. Save it as `certificate.p12` with a password.
2. Create an app-specific password at [account.apple.com](https://account.apple.com),
   under **Sign-In and Security**, **App-Specific Passwords**.
3. Store the secrets, then delete `certificate.p12`:

   ```bash
   base64 -i certificate.p12 | gh secret set MACOS_CERTIFICATE_BASE64
   gh secret set MACOS_CERTIFICATE_PASSWORD
   gh secret set MACOS_NOTARY_APPLE_ID
   gh secret set MACOS_NOTARY_PASSWORD
   gh secret set MACOS_NOTARY_TEAM_ID --body 5XV6P36QZR
   ```

The release fails if any of them is missing. CI's builds are not
signed.

To sign and notarize a local build, set `MACOS_SIGN_IDENTITY` to the name of
the certificate in your keychain, and the three `MACOS_NOTARY_*` values, before
running `ports/desktop/package.sh`:

```bash
MACOS_SIGN_IDENTITY="Developer ID Application: Rangel Reale (5XV6P36QZR)" \
MACOS_NOTARY_APPLE_ID=... MACOS_NOTARY_PASSWORD=... MACOS_NOTARY_TEAM_ID=5XV6P36QZR \
  ./ports/desktop/package.sh dist
```

The Windows installer is not code-signed. The iOS IPA is not signed either, and
iOS installs only signed apps: see [Installing the release IPA](../ports/ios/README.md#installing-the-release-ipa)
for how to sign it.

## Screenshots

The screenshots in [screenshots/](screenshots/) come from the debug server
connected to a real unit, captured in a 390×844 phone viewport at 2× scale.
`queue.png` shows the same page with sample songs, without a unit.

## Project page

<https://rrgmc.github.io/ck-karaoke/> is built from `site/`: one HTML file per
language, a style sheet and a script that points the download links at the
latest release. `./site/build.sh` (or `task site`) assembles it in `dist/site`
with the screenshots and the icons; serve that directory with any static file
server to preview it. A push to `master` that changes the page publishes it
through `.github/workflows/pages.yml`. Keep both languages in step, and update
them when the README's download or help text changes.

## Further reading

- [PROTOCOL.md](PROTOCOL.md): the device protocol.
- [ARCHITECTURE.md](ARCHITECTURE.md): how the server and the ports fit together,
  and the design rules that keep them working.
- [QUEUE-MANAGER.md](QUEUE-MANAGER.md): the queue manager, which serves
  KaraokeMachine's API for KM Remote.
