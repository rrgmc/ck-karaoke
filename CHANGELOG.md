# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

For version 1.10.0 and earlier, see the
[releases page](https://github.com/rrgmc/ck-karaoke/releases).

## [1.13.0] - 2027-01-01

### Added

- The apps tell you when a newer version is out. CK Karaoke, CK Queue Remote and CK Queue Manager look on GitHub once a day, and a notice offers to download the new version, to hide it until later or to skip it. The settings have **Check now** and a switch for the daily check. Copies from Google Play and the iPhone and iPad app do not check.

### Fixed

- On the desktop for macOS, the YouTube links of the songs open in the browser. They did nothing before.

## [1.12.0] - 2026-12-31

### Added

- **Try the demo** opens a simulated karaoke machine with invented songs, to look around without a real one. It is on the Songs tab while there is no song list, and in Settings.
- Settings links to the privacy policy.

### Changed

- The queue manager's operator and configuration page has the apps' new look: clearer, larger buttons with proper icons, in light and dark, and it fits a narrow window.
- CK Queue Remote's buttons are amber, the color of its icon, so it is easy to tell from CK Karaoke.
- The button that looks a song up on YouTube shows a plain screen instead of YouTube's own mark.

## [1.11.0] - 2026-12-19

### Changed

- The app has a new look: clearer, larger buttons with proper icons, in the colours of the app icon.

### Fixed

- Android: the notification stays visible while the app is connected, even after you dismiss it on Android 14 or later.
- On a first start, the apps say at once that they are looking for the karaoke
  device or the queue manager, instead of calling it unreachable.
- CK Queue Remote has its own icon on iPhone and iPad.
