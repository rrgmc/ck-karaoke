# Native apps for iOS and macOS

CK Karaoke and CK Queue Remote with SwiftUI screens, for iOS 17 and macOS 14 or
newer. Both come from the same sources. **They are trial apps**: their names and
IDs are their own, so they install beside the released apps and never open their
data. On iOS they open to the first start, and then to the songs, the artists,
*Now* and *Queue*; *Favorites* and *Settings* are empty places so far. On macOS they
have the gallery of their shared pieces alone.

The plan is in [docs/plans/native-apps.md](../../docs/plans/native-apps.md).

## Where things are

| Path | What it is |
|---|---|
| `project.yml` | the Xcode project, which [XcodeGen](https://github.com/yonaskolb/XcodeGen) writes; edit this file and never the project |
| `Identity.xcconfig` | the names and IDs of the apps, and the signing team |
| `core.sh`, `Core` | the Go core: its build, and the Swift package `CKCore` that the screens call |
| `Shared/App` | the app model, the frame of tabs or sidebar, which app this is, its data folder, its launch arguments and its words |
| `Shared/FirstStart` | what shows until the app has a song list |
| `Shared/Songs` | the songs and the artists |
| `Shared/Control`, `Shared/Favorites`, `Shared/Settings` | the other screens, and what they put on a song's row |
| `Shared/Pieces` | the shared pieces: buttons, rows, filters, banners, the player, the sidebar |
| `Shared/Lists` | the long list, its saved place, and the trial list with invented songs |
| `Shared/Gallery` | the gallery and its samples, in debug builds alone |
| `Shared/Assets.xcassets`, `CKKaraoke`, `CKQueueRemote` | icons and colors, which `internal/cmd/gennative` writes, and the system's permission texts in `*.lproj` |
| `iOS`, `macOS` | what only one system has |
| `UnitTests`, `UITests`, `ScrollingTests` | the tests |

`AppVariant.current` says which of the two apps a build is. The build decides it
with the condition `CK_APP_KARAOKE` or `CK_APP_QUEUE`. No other file looks at the
condition.

**The words of the screens come from the Go core**, as a table for one language
with the keys of the package `i18n`. The pieces read them from `Words` in the
environment: `words("Add to queue")`. Without a table a key is its own English
text. Only the texts that the system shows are in `.strings` files.

## The screens

**`AppModel` is the one model of the app.** It opens the session, has the one loop
over its `updates`, and holds the newest of each. Screens read it from the
environment: `@Environment(AppModel.self)`. They ask the session through `ask`,
which shows the sentence of a failure, or `attempt`, which returns it.

- **What one screen shows has a model of its own** in `ScreenModels`, such as
  `SongsModel`. All of them are made anew when the song list changes between the
  real one and the demo's.
- **`AppScreen` has a case for each screen**, and `RootView` draws it: in tabs, or
  in the sidebar with `PlayerStrip` under it. Each screen has a `NavigationStack`
  of its own. `app.screen = .now` goes to one.
- **The buttons of a song's row come from the folder of their screen**, as
  extensions of `SongLine`: `Control/SongControls.swift` has what the machine
  does, and `Favorites/SongFavorites.swift` the star. A list never knows them.
- **`app.gap` is what to say while no machine answers.** It waits five seconds,
  because an app that comes back to the screen is offline for one.
- **The app closes the connection after it leaves the screen**, and opens it again
  when it returns. `Leaving` holds it for about 25 seconds, as long as iOS lets the
  app run, so a look at another app costs nothing. It closes before iOS freezes the
  app, and when the person ends the app.
- **The answer to a press stands on its row.** `ControlModel` has the presses on
  songs and on the queue as `RowPresses`, by the ID of the song or of the entry.
- **The queue on the screen stands still while a song moves.** A unit takes songs
  out and adds them back, and tells each step. `ControlModel` shows the new order
  when the machine has answered, and then what it tells.
- **The player shows only what the machine tells.** A press on the key or a volume
  changes nothing on the screen until the next update.

## Starting an app for a test

Trial apps take these arguments, in Release builds too. Debug builds also have
`-stage <state>`, which shows a state of the first start that needs a machine:
`searching`, `denied`, `connected`, `downloading`, `failed` or `closed`.

| Argument | Effect |
|---|---|
| `-address <address>` | looks for the machine there, and not on the whole network |
| `-folder <name>` | keeps the app's data in a folder of that name, which starts empty |
| `-songs <file>` | opens the app over a song list: a path, a file in the app's data folder, or `demo` for a copy of the demo's songs |
| `-songs-row <row>` | opens that song list at that row |

`-songs` begins anew at each start, unless `-folder` names a folder, and never
searches the network. **Without `-address` or `-songs`, the app searches the
network.** Give every test `-address 127.0.0.1:9`, where nothing answers.

## Building

It needs Go, Xcode with the iOS platform, and XcodeGen (`brew install xcodegen`).

```bash
ports/apple/build.sh               # both apps, for the simulator and this Mac
ports/apple/build.sh --device      # ...and for a device, unsigned
ports/apple/build.sh --no-app      # the Xcode project alone
ports/apple/core.sh --test         # the tests of the Go core from Swift, on this Mac
ports/apple/test.sh                # the unit tests, on a simulator
ports/apple/test.sh --mac          # the same on this Mac, without those of the long list
ports/apple/test.sh --all          # and the tests that use the app, and open every page of the gallery
                                   # It starts the small karaoke unit of internal/cmd/fakeunit for them
```

Everything that they make is in `ports/apple/build`, `ports/apple/Generated`,
`ports/apple/Core/Frameworks` and `ports/apple/CKNative.xcodeproj`, which git
ignores. After a change in Go, run `build.sh` or `core.sh` before building in
Xcode. The version comes from
`version/VERSION`. `XCODE` names another Xcode than `/Applications/Xcode.app`.

**CI runs only `test.sh --mac`.** On its computer, the start of a simulator took 90 seconds and left a load of more
than 370 on 3 cores, and the tests did not finish in 20 minutes. So run `test.sh` by hand after a change of a list
or of a piece, on an iPhone and on an iPad.

### Signing

The scripts sign nothing with a certificate. To run on a device, put the ID of
your team in `ports/apple/Local.xcconfig`, which git ignores, and press Run in
Xcode:

```
CK_DEVELOPMENT_TEAM = <your team ID>
```

## The Go core

`import CKCore` gives the screens a `Session`: an `async` method for each step,
and `updates` with what changed. [ports/native/README.md](../native/README.md)
has an example and the rules. The files in `Core/Sources/CKCore/Generated` are
written by `task native:generate`.

To run the core on a device, start a trial app with one of these arguments.
Release builds have them too, as long as the apps are trial apps.

| Argument | Effect |
|---|---|
| `-core-check` | searches the network for the unit, shows each step with its time, and then the songs |
| `-core-check demo` | does the same in the demo, without the network |
| `-core-songs <file>` | shows the songs of that song list file in the app's data folder, or of the `demo` |

## The gallery

Each piece has samples, in `#if DEBUG` at the end of its file, and a case in
`GalleryPage`. Give a new piece both. `-gallery list` opens the list of its pages.

| Argument | Effect |
|---|---|
| `-gallery <page>` | opens one page, such as `songs` or `player` |
| `-dark YES` | dark colors |
| `-largest-text YES` | the largest text |

```bash
ports/apple/gallery.sh <folder>             # every page in light, dark and the largest text
ports/apple/test.sh --pictures <folder>     # every page as the system shows it, with its bars
```

Look at the pictures after each change of a piece.

## Lists on old devices

The list of songs has more than 10,000 rows, and it must scroll without dropped
frames on an iPad (6th generation) with iPadOS 17. A simulator is too fast to
show a mistake.

- **Use `LongList` for songs.** It is a `List`, which uses its rows again. A
  `LazyVStack` builds each row anew.
- **Each element of a `ForEach` is exactly one view.** With a bare `if` in it, the
  list builds every row to count them.
- **No view reads the place of the list while it scrolls.** `ListScroll` keeps
  the place, and nothing that a view watches changes with it.
- **A row is light.** It has no menu, no popover and no `GeometryReader` of its
  own, and it does not measure itself. What a row opens hangs on the list's
  screen. Words that are the same on every row are read once, as
  `SongRow.Labels`.
- **A row keeps its height** when its state changes, so nothing moves under a
  finger.
- **Nothing newer than iOS 17.0** without `if #available` and a plain version.

To look at the list, start a trial app with `-long-list 11000`. It invents that
many songs. `-long-list-page 50` adds them fifty at a time, and
`-long-list-row 9000` opens the list there. Release builds have these arguments
too, as long as the apps are trial apps.

To measure it, connect a device, unlock it, and run:

```bash
ports/apple/scrolling.sh <device ID>
```

With `CK_SONGS=song.db` before it, two of the tests read the song list that the app
has downloaded, through the Go core: one in a bare list, and `testTheSongScreen` in
the real screen. Without it, they take the demo, whose list is too short to
measure. The name of a test after the device ID runs that one alone.

It installs a Release build, swipes, and prints the frame rate and the hitches,
which are the frames that came too late.

## From trial to release

`Identity.xcconfig` is the one file to change: give the apps their real IDs and
names, and leave `CK_TRIAL_CONDITION` empty, which takes the trial list out.
`DataFolder` then uses the folders of the released apps.
