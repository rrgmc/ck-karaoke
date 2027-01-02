# Plan: native apps for Android, iOS and macOS

**What.** CK Karaoke and CK Queue Remote become native apps on Android, iOS and macOS. They do what
the web-based apps do today, and each platform draws them with its own controls. They keep the icons,
the colors, the words and the data of the apps that people have.

**The web app stays.** Windows and Linux go on shipping it in the Wails window, and
`cmd/ck-karaoke-server` goes on serving it. The queue manager and its tray app do not change.

**The model is KaraokeMachine's KM Remote**, which made this move in its release 1.43.0. Its plan
([`remote-native.md`](https://github.com/rrgmc/karaokemachine/blob/master/docs/plans/remote-native.md)),
its decisions (`docs/decisions/remotes.md`) and its two projects under `ports/remote` are the
reference. The general lessons are in the
[Swift](https://github.com/RangelReale/personal-ai-shared/blob/master/app-guides/swift.md) and
[Android](https://github.com/RangelReale/personal-ai-shared/blob/master/app-guides/android.md) guides.

## Requirement: the old iPad

**Every iOS milestone ends on an iPad (6th generation) with iPadOS 17, in a Release build.** That
device cannot get a newer system. KM Remote runs on it, and these apps must run as well.

- **iOS 17.0 is the minimum**, in `project.yml` and in the Go build. Anything newer stands behind
  `if #available` and has a plain version for iPadOS 17.
- **The lists follow what KM Remote measured there**: a `List` and never a `LazyVStack`, exactly one
  view for each row, no menu or popover on a row, and no view that watches the scroll position. The
  song list has about eleven thousand songs.
- **The target is KM Remote's own result**: about 55 frames a second and no hitches in fast swipes
  through the song list, measured far down the list with seven rounds or more.
- **The QR reader uses AVFoundation.** VisionKit's scanner does not run on that iPad.
- **The simulator proves none of this.** It runs iOS 27 on the Mac's processor.
- **A trial app goes on the iPad first**, with an ID and data of its own (`com.rrgmc.ckkaraoke.native`,
  shown as *CK Native*). The installed app and its favorites stay untouched until milestone 11.

## What is chosen

| Question | Answer |
|---|---|
| Core | The Go code of today, linked into the app. No web server and no web view inside a native app |
| iOS and macOS | One SwiftUI project in Swift 6. iOS 17 and macOS 14 are the minimum |
| Android | Kotlin, Jetpack Compose and Material 3, with the versions of the shared guide. Android 8 (API 26) stays the minimum, and `arm64` the only processor |
| Two apps | Both come from the same sources, as today. Which one is fixed when the app is built |
| Order | iOS, then Android, then macOS. CK Karaoke first, then CK Queue Remote |
| Dark mode | The native apps follow the system. The web pages stay light |
| Tablets and the Mac | A sidebar, the list beside it, and a player bar that is always visible |
| Starting point for the screens | KM Remote's Swift and Kotlin pieces, copied and adapted: buttons, rows, filters, lists, QR reader, backup steps, sidebar, menu bar |

## What differs from KaraokeMachine

| | KM Remote | Here |
|---|---|---|
| Core | Rust, with bindings made by UniFFI | Go, which UniFFI does not support. See [The bridge](#the-bridge) |
| Connection | HTTP. Nothing is open between two requests | CK Karaoke holds a RakNet session. Opening one takes several steps, and the unit has a limited number of places. The app must keep it alive, and close it cleanly |
| Apps | One | Two, which also send favorites to each other |
| Demo | None | A simulated unit. Apple's reviewers need it, and the tests use it |
| Now | Position slider and song length | Position and lyrics, without a length. Song, microphone and echo volumes |
| Queue | Moves to any place at once | The unit removes songs and adds them back, which takes seconds |
| Song list | Copied from the machine, often | Downloaded once, or imported from a file |
| Mac | Apple silicon only | Apple silicon and Intel, as the disk image today |

## How it is built

```
SwiftUI (iOS, macOS)      Compose (Android)          templates, routes, cookies
          \                  /                                  |
           ports/native (C API, JSON)                         webui
                     |                                          |
                  session ------------------+------------------ server
                                            |
                                          flows       what each action does, and every sentence
                                            |
                      client   catalog   favorites   queue/remote   demo   updates   i18n
```

**`flows` is new, and it is the main Go change.** Today the steps behind each button are inside the
handlers of `webui`, mixed with forms, cookies and HTML. These move to `flows`, and return typed
results:

- `Backend` with its optional interfaces, `Capabilities`, `Status`, `Queue` and the errors;
- `Device`, the long-lived session to the unit;
- browsing, the queue with its titles, the player, favorites, sharing, backup, the song list, the
  settings, the singer and the host;
- the sentences that these answer with.

`webui` keeps the templates, the routes, the cookies and the event stream. Names that it exports today
stay as aliases, because `docs/LIBRARY.md` lists the package.

**`session` is the whole app without a socket.** It opens the data folder, picks the backend, downloads
the song list, runs the demo, and tells each change. `server.Run` and the native apps then assemble the
same parts. Preferences that are cookies today go to `preferences.json` in the data folder.

### The bridge

**Four C functions, with JSON as the message format:** open, call, next update, and close.

- `call` takes the name of a step and its values, and answers when the step is done.
- `next update` waits until something changed. It returns the newest state of each kind, so a slow or
  frozen app gets the present and no backlog.
- Neither needs a callback from Go into Swift or Kotlin. Both block, so the apps call them on threads
  of their own and never on Swift's shared task threads.
- **The Swift and Kotlin types are generated** from the Go types by `internal/cmd/gennative`, and
  committed. CI fails when they are out of date. A changed field is then a compile error, as with UniFFI.
- Swift links a static archive, as `ports/ios` does today. Kotlin loads a shared library through JNA,
  as KM Remote does.

| Alternative | Why not |
|---|---|
| `gomobile bind` | It cannot pass a list of records, has no `async` calls, and is still experimental |
| The web server with a JSON API | It keeps a server running on the phone. KaraokeMachine turned it down for the same reason |
| A new core in Swift and Kotlin | The protocol, the search and the favorites would exist three times |

**Checked on 2027-01-02:** the present iOS bridge compiles as a shared library for Android with NDK
28.2 and 16 KB pages (18 MB), and as an archive for iOS 17, and for macOS 14 on both processors. It was
compiled, and not run.

### Words, icons and colors

- **The words stay in `i18n`**, in English and Brazilian Portuguese. Only texts that the system shows,
  such as the camera permission, are in platform files.
- **The icons come from `webui/templates/_icon.html`.** `gennative` writes them as an Apple asset
  catalog and Android drawables.
- **One table holds the colors**, with a light and a dark value for each name. Light is today's
  `app.css`. CK Karaoke stays teal and CK Queue Remote amber. A test checks the contrast.

### Where the files go

| Path | Holds |
|---|---|
| `flows`, `session` | the steps, and the app without a socket |
| `ports/native` | the C API |
| `ports/apple` | the XcodeGen project: `Shared`, `iOS`, `macOS` |
| `ports/android-native` | the Gradle project. In milestone 11 it becomes `ports/android`, and today's `ports/android` and `ports/ios` become `ports/android-web` and `ports/ios-web` |

## What the person sees

| Today | iPhone | Android phone | iPad, Android tablet, Mac |
|---|---|---|---|
| Tab bar: Songs, Now, Queue, Settings | Tab bar | Navigation bar | Sidebar. On the Mac, Settings is the Settings window |
| Songs, Artists, Favorites switch | Segmented control | Filled track | Sidebar entries |
| Search box, language, A–Z | `.searchable`, menus | Filled field, menus | Search field in the toolbar, and the same menus |
| ⋯ shows *play next* and *play now* on every row | The same | The same | The same |
| Folder sheet for the star | Sheet | Bottom sheet | Popover |
| Now: transport, key, tempo, volumes, melody, lyrics | The same, with round buttons | The same | Player bar with the song, and the full card one click away |
| Queue: ↑, ↓ and ✕ | The same, and a swipe removes | The same | The same |
| QR code, backup, song list file | Camera, share sheet, Files | Camera, system pickers | Camera, save and open panels |
| Banner when the unit is away | A message once, and gray buttons | The same | The player bar's place says it |

**CK Queue Remote has five tabs at most**, because an iPhone shows no more: Songs, Now, Queue, Host and
Settings. *My songs* stands at the top of Queue, as in KM Remote.

**These stay the same, by decision:**

- Volumes have a plus and a minus button on every platform, and no slider. The unit has 13 steps.
- The transport is on Now. The player bar has none, so nobody stops a song by accident.
- ⋯ is off at each start, and needs turning on.
- CK Queue Remote has no way to reach the unit.
- Sharing and restoring only add songs.
- The iOS apps and the copies from Google Play do not check for newer versions.

**These differ on purpose:** dark mode, a word under every tab, and a field for the unit's address in
Settings. Today that field appears on iOS only after a failure.

**The queue has no dragging.** On the unit, each place that a song moves costs several commands, and
works only while a song plays.

**Left out:** widgets, Live Activities, lock-screen controls and watch apps.

## When the app leaves the screen

| | Today | Native |
|---|---|---|
| iOS | The session closes when the background time ends, after about 26 seconds | The same |
| Android, CK Karaoke | A service with a notification holds the session for ten minutes | The same |
| Android, CK Queue Remote | The same service | No service. The app stops asking the queue manager, and asks again when it returns |
| macOS | The session stays while the window is open | The same |

**In CK Karaoke for Android the service stays, with its notification, its permissions and Google Play's
form.** What it holds changes: today a server process, and then the session inside the app.

**The reason is RakNet.** A session is a connection with a state, and not a request that can be repeated:

- Opening one means the RakNet connection, then the session frame, then the unit's echo. A command sent
  before the echo is lost.
- It stays alive only while the app answers. An app that Android freezes goes silent.
- Closing it takes about a second, until the unit has been told. Without that the unit keeps the place.

**So the service owns the session, and no screen does.** Screens only show its state and send commands.
Turning the phone, leaving a screen or closing the activity never touches the connection. These rules
of `ports/android/README.md` stay as well:

- The type is `connectedDevice`, and the service never returns `START_STICKY`.
- The ten minutes start when the app leaves the screen. Coming back cancels them.
- *Stop* in the notification, and swiping the app away, end the session at once.
- **The session closes before the service stops.** After that Android may freeze the app, and the unit
  would keep a place for a phone that has gone.
- Coming back after the ten minutes opens a new session without a tap.

**CK Queue Remote for Android has no service.** It speaks HTTP to the queue manager, so there is no session
to keep. The service, its permissions and the notification question are only in the manifest of CK Karaoke.

## The branch `native-apps`

**All milestones are merged into the branch `native-apps`, and not into `master`.** KaraokeMachine worked
the same way. `master` stays ready for a release of the web-based apps at any time.

- `native-apps` starts from `master`, with this plan as its first commit.
- Each piece of work has its own worktree, made from `origin/native-apps`, and a pull request with
  `--base native-apps`.
- **Merge a pull request only after its check `CI passed` is green.** GitHub protects `master` only, so
  auto-merge does not wait for the check on this branch.
- **Merge `master` into `native-apps`** before each milestone, and after each change to `webui` or
  `server` there. Milestone 1 moves that code, so a late merge means conflicts.
- Fixes to the released apps go to `master` as always, and reach `native-apps` with that merge.
- `flows` changes code that is released. Its pull request only moves code, and the tests of the web
  pages must pass unchanged.
- **CI gets a component for each new folder**, with its path rules, in the pull request that adds the folder.
- At the end of each milestone, run the CI workflow by hand on `native-apps`, so that every platform is tested.
- Changelog fragments wait for milestone 11.
- **Nothing goes to `master` before milestone 11.** Then one pull request brings everything, with the
  label `ci:full` and a merge commit. A rebase would replay the merges from `master`.

## Milestones

A milestone is finished when its tests pass and the app ran against a real unit or queue manager. Every
command that changes stored state on the unit still needs the owner's yes.

### 0. The decision

- [x] The branch `native-apps`, with this plan.
- [x] The [choices of the owner](#choices-of-the-owner).
- [x] `docs/ARCHITECTURE.md`: native screens over the Go core, and who assembles what.
- [x] The same in the rules of `CLAUDE.md`.

### 1. `flows` and `session`

- [x] Move the backend types and `Device`. No change in behavior.
- [x] Move the steps in one pull request, with one commit for each group: songs and queue, player,
      favorites, sharing and backup, song list and settings, singer and host.
- [x] `session`, with the demo, the preferences file and the stream of updates. `server.Run` uses its parts.
- [x] The debug server runs against a unit as before. So do connecting, the song list, and closing and
      opening the session again, through `session`.
- [ ] The Windows app runs against a unit as before.
      Checked without a unit: the debug server starts, prints its `listening` line, serves its pages in
      the demo and ends cleanly. Left: the debug server and the Windows app against a real unit.

### 2. The bridge

- [x] `ports/native` and the generator, for types, icons and colors, with its check in CI.
- [x] Go tests: open without a unit, browse, queue a song in the demo, lose the connection, close cleanly.
- [x] One Swift test and one Kotlin test that load the library, call it and receive an update.
- [x] Builds for the iOS device and simulator, macOS on both processors, and Android with 16 KB pages.
- [x] **On the iPad:** a bare app that opens the session, finds the unit and lists songs. This proves
      iPadOS 17 before any screen is built. A list of 11,999 songs scrolled at 55.8 frames a second.

### 3. iOS: find the unit and browse

- [x] The project, the build script, a `task`, and the trial app.
- [x] The shared pieces in light and dark, with a gallery. CI runs the unit tests on macOS. Those of the long
      list need a simulator and run by hand: `ports/apple/test.sh` on an iPhone and on an iPad.
- [x] First start: local network permission, the search, an address typed by hand, the download with
      its progress, the import of a file, and the demo.
- [x] Songs and artists: search, language, A–Z, endless scrolling, and the place in the list. The frame has
      empty places for *Now*, *Queue*, *Favorites* and *Settings*. The rows have no buttons yet.
- [ ] **On the iPad:** browse with the unit on and off. Measure the scrolling against the target:
      `CK_SONGS=song.db ports/apple/scrolling.sh <device ID> testTheSongScreen`.

### 4. iOS: control

- [ ] `+`, *play next* and *play now*, with the answer on the row.
- [ ] Now, with the lyrics, and the queue.
- [ ] The session closes in the background and comes back without a tap.
- [ ] **On the iPad and an iPhone:** an evening beside the current app.

### 5. iOS: favorites

- [ ] Folders, the star and its sheet.
- [ ] Share by QR code, in both directions with the current app.
- [ ] Backup and restore, with a file from the current app.
- [ ] **On the iPad:** the camera reads a code.

### 6. iOS: CK Karaoke complete

- [ ] Settings: language, unit, name on the unit, song list file, demo, licenses, privacy.
- [ ] The iPad layout: sidebar and player bar, both ways up and in a narrow window.
- [ ] VoiceOver, large text, landscape, Portuguese.
- [ ] Every route of `webui` is checked against the app. A missing one is built, or listed here.
- [ ] **Stop and decide** whether the result is good enough to go on. Correct the design before it is copied.

### 7. iOS: CK Queue Remote

- [ ] The search for the queue manager, and its song list.
- [ ] Requests, the singer's name, *My songs*, the access code and the Host tab.
- [ ] Favorites sent between the two apps, also when one of them is still web-based.
- [ ] **On the iPad:** a guest and a host, against a queue manager.

### 8. Android: CK Karaoke

- [x] The Gradle project with its wrapper, a `task`, and the shared pieces with a gallery.
- [x] The NDK build of the Go core, and JNA in the app.
- [x] Plus and minus buttons for the volumes, in place of the sliders of the shared pieces.
- [ ] Everything in milestones 3 to 6, with the back gesture, edge-to-edge drawing and TalkBack.
- [x] The service with its notification, and the one model that the screens will use. The place is free after the
      time limit, after *Stop* and after swiping the app away, on an emulator with the unit of the tests.
- [x] The same on a phone with the real unit. After *Stop*, after swiping the app away and after the ten minutes,
      the last ones locked and off the charger, the session closed before the service ended. It held until then.
- [ ] **On a phone and the tablet emulator**, with the release build.

### 9. Android: CK Queue Remote

- [ ] The second flavor, the sweep for the queue manager, and milestone 7's screens.
- [ ] No service, no notification and none of their permissions in this flavor, checked in the built APK.
      The state is current again right after the app returns.
- [ ] Favorites between the two apps, through today's intent and its signature permission.

### 10. macOS: both apps

- [ ] Sidebar, player bar, Settings window, and a menu bar with a shortcut for each command.
- [ ] Save and open panels, the camera, and the notice about a newer version.
- [ ] Debug builds have an ID and a data folder of their own, so no test opens real favorites.

### 11. The switch

**A native app replaces the web-based one and keeps its data.** The Go core writes the files in both, so
nothing is converted.

| | ID, for CK Karaoke and CK Queue Remote | Data folder, as today |
|---|---|---|
| Android | `com.rrgmc.ckkaraoke`, `com.rrgmc.ckqueueremote` | `files/data` |
| iOS | the same | `Application Support/ckkaraoke` |
| macOS | the same | `Application Support/CK Karaoke`, `CK Queue Remote` |

- [ ] **Take over the rest at the first start:** the typed address and name (`SharedPreferences`,
      `UserDefaults`) and the chosen language, a cookie of the web view. Prove this on each platform first.
- [ ] Android keeps the activity `com.rrgmc.ckkaraoke.MainActivity` in both apps, or the icon leaves the
      home screen.
- [ ] Packages with today's file names: signed APK and AAB, unsigned IPA, signed and notarized universal
      disk image with the camera entitlement. `release.yml`, the manifests and the notes follow.
- [ ] **Keep the web-based phone apps, to build by hand.** Their folders become `ports/ios-web` and
      `ports/android-web`. They get IDs and names of their own, so that they never replace a native app.
      CI builds them when their own files change and in a full run. No release contains them.
- [ ] The release stops packaging the Wails app for macOS. Building it by hand there still works.
- [ ] Update tests from the last web-based release, with favorites, a name, an address and a language:
      Android emulator, iOS simulator, macOS.
- [ ] **On the iPad:** update the real app from the last web-based release. The favorites stay.
- [ ] Windows and Linux: the packages install over the older ones, and nothing changes for the person.
- [ ] Documents: README in both languages, site, `BUILDING.md`, `ARCHITECTURE.md`, the privacy policy
      (it mentions the server inside the app), the store texts and pictures, the French declaration, and
      the port table in `CLAUDE.md`.
- [ ] The owner's full test, with packages built from `native-apps`.
- [ ] Add the lessons to the shared guides, and delete this plan.
- [ ] One pull request from `native-apps` into `master`, then a normal release.

**What the update takes away**, which the release notes must say first:

- **iOS 15 and 16**, and **macOS 10.13 to 13**, keep the version they have.
- The installed Mac app still announces the new version there, because the manifest names no minimum system.

## Risks

| Risk | What is done about it |
|---|---|
| `flows` breaks the web app of Windows and Linux | It comes first, in a pull request that only moves code, with the page tests unchanged |
| `native-apps` and `master` drift apart | `master` is merged in before each milestone and after each change to the same code |
| The iPad is too slow, or a control is missing on iPadOS 17 | A bare app runs there in milestone 2, and each iOS milestone ends there |
| An app that Android freezes keeps its place on the unit | The service keeps the app running until the session is closed, and milestone 8 checks it on a real unit |
| The Go library behaves differently inside an Android app than as a process | The Kotlin test in milestone 2 comes before any Android screen |
| The web-based phone apps stop building, because nobody uses them | CI builds them when their files change, and a full run builds them too |
| Two projects copy KM Remote's pieces and then drift apart | Accepted. A shared library for both is worth a look after the switch, and not before |

## Choices of the owner

Made on 2027-01-02:

1. **All milestones go to the branch `native-apps`**, and to `master` at the end.
2. **CK Karaoke for Android keeps the background service** and its notification, because a RakNet session
   is not trivial to open and to keep. CK Queue Remote has no such session, and loses the service.
3. **The web-based iOS and Android projects stay**, to build by hand, as in KaraokeMachine.
4. **The App Store waits for the native app.** Nothing was sent to Apple yet, and its pictures and
   texts would change.
5. **Volumes have plus and minus buttons** on every platform.
