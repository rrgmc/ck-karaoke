# CK Karaoke and CK Queue Remote, as native Android apps

Both apps drawn with Jetpack Compose and Material 3, for phones and tablets with Android 8 or later.
They have no screens yet. What is here is the project, the shared pieces that the screens are made of, and a
gallery that shows them. [The plan](../../docs/plans/native-apps.md) says what comes next. The released apps are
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

## What is where

All of it is under `app/src`:

| Path | Holds |
|---|---|
| `main/.../core/` | the Go core: `Session`, and the types and steps that `internal/cmd/gennative` writes |
| `main/.../pieces/` | the buttons, rows, filters, notices, player, sheets and frame that every screen is made of |
| `main/.../lists/` | a list that reads on by itself and keeps its place |
| `main/.../words/` | `Words`, the table of the interface's words |
| `main/.../theme/` | the theme, over the generated palettes |
| `main/.../theme/Palette*.kt`, `*/res/` icons and launcher icons | written by `internal/cmd/gennative`. Never edit them: see [Icons and colors](../../docs/BUILDING.md) |
| `debug/.../gallery/` | every piece with its samples and previews, in a debug build alone |
| `test/`, `testDebug/` | the tests that need no device |
| `androidTest/` | the tests on a device |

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

**R8 runs on a release only, and what it removes fails only on a device.** `-Pshrink` gives a debug build the same
rules, for a look at the gallery:

```bash
./ports/android-native/build.sh debug unit -Pshrink
```
