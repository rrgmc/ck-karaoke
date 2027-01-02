# CK Karaoke and CK Queue Remote, as native Android apps

Both apps drawn with Jetpack Compose and Material 3, for phones and tablets with Android 8 or later.
They have no screens yet. What is here is the project, the shared pieces that the screens are made of, a gallery
that shows them, and the connection with its service. [The plan](../../docs/plans/native-apps.md) says what comes next. The released apps are
in [`ports/android`](../android/README.md).

## Two flavors, and the trial identity

| Flavor | App | Trial name | Trial ID |
|---|---|---|---|
| `unit` | CK Karaoke, for the unit | CK Native | `com.rrgmc.ckkaraoke.trial` |
| `queue` | CK Queue Remote, for the queue manager | CK Queue Native | `com.rrgmc.ckqueueremote.trial` |

**With the trial identity, these apps install beside the released ones** and never touch their favorites.
`isTrial = false` in `app/build.gradle.kts` gives them the real names and IDs. `device.sh` names the IDs too.

**The first activity never changes its name:** `com.rrgmc.ckkaraoke.MainActivity`, in both apps. With another
name, the icon would leave the home screen in an update.

## Building

```bash
export JAVA_HOME=<a JDK 17 or 21>
export ANDROID_HOME=<the Android SDK>
task android:native                       # both debug apps
task android:native:check                 # both kinds of both apps, the unit tests and lint, as in CI
./ports/android-native/build.sh release unit
```

It needs Go, and the Android SDK with its Android 37 platform and the NDK that `ndkVersion` names. The Gradle wrapper
brings Gradle. Every version is in `gradle/libs.versions.toml` and `app/build.gradle.kts`. The version of the apps
comes from `version/VERSION`.

A release is signed with the key that `CK_KEYSTORE_FILE` names, with the same settings as
[`ports/android`](../android/README.md), and with the debug key when nothing names one. The settings
come from the environment, from `~/.gradle/gradle.properties` or from `local.properties`, which git ignores.

## The Go core

The package `core` gives the screens a `Session`: a `suspend` function for each step, and `updates` with what changed.
[ports/native/README.md](../native/README.md) has an example and the rules. `Records.kt` and `Steps.kt` are written by
`task native:generate`; never edit them.

- **Gradle builds `libckcore.so` itself**, in the task `buildCore`, for `arm64-v8a` alone. It needs Go and the NDK of
  `ndkVersion`, and does nothing when no Go code changed. The library has memory pages of 16 KB.
- **`-Pstore` is for an app store**, which updates the app by itself. The core then has no check for updates.
- **JNA calls the C functions**, by the names in `Core.kt`. `app/proguard-rules.pro` keeps them in a release.
- **`org.json` reads the messages.** It is part of Android, so the app starts without loading another library, and R8
  needs no rule for it.

`abiFilters` leaves the libraries for other processors out of the app. An app that has one processor for only a
part of its libraries installs there and then fails.

A debug build can run the core step by step and show its songs, in the demo or, without `demo`, with the unit on the
network. The times are on the screen and in the log:

```bash
adb -s <serial> shell am start -n com.rrgmc.ckkaraoke.trial/com.rrgmc.ckkaraoke.core.CoreCheckActivity --ez demo true
adb -s <serial> logcat -s corecheck ckcore
```

## The connection

**No screen owns the session.** `CkApplication` holds the one `AppModel` of the process, and that holds the `Session`.
Turning the phone or closing the window touches neither. A screen does two things with the model:

- It collects the state, which has a `StateFlow` for each kind of update: `connection`, `now`, `queue`, `songList` and
  so on. `words` has the texts in the chosen language, and `notices` the sentences to show for a moment.
- It calls a step with `model.run { songAction(SongAction.RESERVE, id) }`, which throws a `SessionException` when the
  step fails.

`MainActivity` tells `CkApplication` when it is on the screen. The `ConnectionHolder` of the flavor then decides how
long the connection stays:

| | `unit`: `ServiceHolder` | `queue`: `ScreenHolder` |
|---|---|---|
| On the screen | connected, and `ConnectionService` runs | connected |
| Off the screen | ten minutes more | not connected |
| *Stop* in the notification, or the app swiped away | ends at once | there is no notification |
| Back on the screen | connects again without a tap | the same |

Closing the connection suspends the session. The databases stay open, so the songs and the favorites work without it.
The session opens anew when the phone comes back in another network, language or time zone, which Go cannot see by
itself.

**After *Stop* over the app's own window**, the app stays on the screen without a connection, and `model.isConnecting`
is false. A screen shows that, with a button for `CkApplication.connect()`.

### The service of CK Karaoke

**The service ends after the session, and never before.** When it has ended, Android may freeze the process. The unit
then keeps the place of a session that is still open until it gives up on it, after about half a minute.

- **It never returns `START_STICKY`.** Android would start it again with the app off the screen, where it may not go to
  the foreground.
- **The type is `connectedDevice`**, which Android has for a device that is used over the network. It needs the
  permission `FOREGROUND_SERVICE_CONNECTED_DEVICE` and one from a fixed list. `CHANGE_WIFI_MULTICAST_STATE` is that
  one, because the app finds the unit by a broadcast. Without it, Android ends the app as the service starts.
- **Android sets no time limit for this type**, up to Android 17. The limits are for `dataSync`, `mediaProcessing` and
  `shortService`. The ten minutes are the app's own.
- **The service starts with the app on the screen**, where Android 12 and later allow it. When Android refuses it all
  the same, the connection lasts as long as the app is on the screen.
- **Notifications may be refused.** Android asks at the start, from Android 13. Without them everything else works:
  only the notification and its *Stop* are missing.
- **The person can swipe the notification away** since Android 14. It comes back while the session is open.
- **An app that targets Android 17 (SDK 37) needs the permission `ACCESS_LOCAL_NETWORK`**, which the person grants.
  This one targets 36 and has the access by itself.
- **What ends the process at once leaves the unit untold:** a forced stop, and *Stop* in Android's own list of active
  apps.

Google Play asks about this service in *App content*, in the form for foreground services:

| Question | Answer |
|---|---|
| Type and use | `connectedDevice`: interaction with an external device over a network connection |
| What it does | It keeps the session with the karaoke unit in the local network open, for ten minutes after the person leaves the app |
| If Android delays or interrupts it | The unit drops the phone. Songs cannot be queued until the app connects again |
| Video | The app finds and connects to a unit, controls it, leaves the screen, and shows the notification with *Stop* |

CK Queue Remote has no service, no notification and none of these permissions. `build.sh check` looks for them in its
release APK. All of it is in `src/unit`, with a manifest of its own.

### Starting without the network

**Without an address the app searches the network for a unit.** A debug build takes one from the intent, for tests and
for a developer. `10.0.2.2` is the computer, seen from an emulator:

```bash
go run ./internal/cmd/fakeunit             # a small unit on this computer, which tells how many sessions are open
adb -s <serial> shell am start -n com.rrgmc.ckkaraoke.trial/com.rrgmc.ckkaraoke.MainActivity \
  --es address 10.0.2.2:19510 --es folder try --ei hold 20
```

`--ez demo true` opens the demo, for which the address can be `127.0.0.1:9`, where nothing answers. `folder` is a data
folder among the files that Android may delete, and `hold` the seconds that take the place of the ten minutes. The
extras only count together with an address, and a release ignores them all.

## What is where

All of it is under `app/src`:

| Path | Holds |
|---|---|
| `main/.../model/` | `AppModel`, the one owner of the session, and its state for the screens |
| `unit/`, `queue/` | what one app has alone: its colors, and how long it keeps its connection |
| `main/.../core/` | the Go core: `Session`, and the types and steps that `internal/cmd/gennative` writes |
| `main/.../pieces/` | the buttons, rows, filters, notices, player, sheets and frame that every screen is made of |
| `main/.../lists/` | a list that reads on by itself and keeps its place |
| `main/.../words/` | `Words`, the table of the interface's words |
| `main/.../theme/` | the theme, over the generated palettes |
| `main/.../theme/Palette*.kt`, `*/res/` icons and launcher icons | written by `internal/cmd/gennative`. Never edit them: see [Icons and colors](../../docs/BUILDING.md) |
| `debug/.../gallery/` | every piece with its samples and previews, in a debug build alone |
| `test/`, `testDebug/` | the tests that need no device |
| `androidTest/`, `androidTestUnit/`, `androidTestQueue/` | the tests on a device, for both apps and for one |

## Words

`words("Queue")` is the text for the key `Queue`. The keys are those of [`i18n`](../../i18n), which are the English
texts, so a key without a translation is shown in English. `words.count(3, "%d song", "%d songs")` chooses between one
and several.

**Write the key out where it is used.** A test reads the keys from the sources and looks for each in
`i18n/pt_br.go`. `strings.xml` holds only what the system shows by itself, in English and Portuguese.

## Rules for a piece

- **It takes values and lambdas.** It knows nothing of the Go core.
- **A word that is always the same comes from `words`.** Everything else is an input.
- **A color is a generated name**, such as `palette.action`, or a Material role that `CkTheme` fills from the
  palette. **An icon is `Mark(R.drawable.ic_plus)`.**
- **Anything that can be touched is at least 48 dp on each side**, and may be drawn smaller. The one exception is a
  `RowButton`. Its area is 40 dp wide and 48 dp high, so that the buttons of a row fit on a phone and do not overlap.
- **A round button keeps its size at every text size.** A button with words grows with them.
- **What could end or skip somebody's song from a list is behind the `ExtraSwitch`**, and not in a menu or a long
  press.
- **A control that this app may not use is not drawn. One that cannot work now is drawn, disabled and explained** to
  TalkBack.
- **A row stacks its parts from text size 1.5**, where they no longer fit side by side.
- **It has a page in `GalleryPage`**, which its previews, its pictures and the accessibility test take.

## The gallery

It has no icon in the launcher, so `adb` opens it, with a page or with the list of all pages:

```bash
adb -s <serial> shell am start -n com.rrgmc.ckkaraoke.trial/com.rrgmc.ckkaraoke.gallery.GalleryActivity \
  --es page Now --es language pt
```

The page `Screen` has the pieces together, as the app will hold them. To save a picture of every other page, in light,
in dark, and at text sizes 1.3 and 2:

```bash
./ports/android-native/device.sh pictures <serial> <folder> [unit|queue]
```

## Testing

```bash
./ports/android-native/device.sh test <serial> [unit|queue]
```

This runs the tests that need a device. They open each page of the gallery, and check it for contrast, size of the
touch targets and labels. Every command for a device takes its serial, so that no connected phone is used by
accident.

On an emulator, the tests of the service also run. They turn the phone, leave the app, press *Stop* and swipe the app
away, and ask the unit of `internal/cmd/fakeunit` whether its place is free. `device.sh` starts that unit, and needs
Go for it. On a phone they are skipped. **No test may start the app without an address.**

**R8 runs on a release only, and what it removes fails only on a device.** `-Pshrink` gives a debug build the same
rules, for a look at the gallery:

```bash
./ports/android-native/build.sh debug unit -Pshrink
```
