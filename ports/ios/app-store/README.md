# CK Karaoke on the App Store

What the owner needs to create the app in App Store Connect: the texts and pictures of its page, and
suggested answers for its forms. These are drafts: nothing here has been sent to Apple. How to build
the app is in [`docs/BUILDING.md`](../../../docs/BUILDING.md).

## Texts

They are in [`listing/`](listing), one folder per language, each text in a file of its own.

| Field | File | Limit |
|---|---|---|
| Name | `name.txt` | 30 characters |
| Subtitle | `subtitle.txt` | 30 characters |
| Promotional text | `promotional-text.txt` | 170 characters |
| Description | `description.txt` | 4,000 characters |
| Keywords | `keywords.txt` | 100 bytes, so an accented letter counts as two |
| Notes for the reviewer | `listing/review-notes.txt`, in English only | 4,000 bytes |

To check the lengths after a change, from this folder:

```sh
python3 - <<'PY'
import pathlib
limits = {"name": 30, "subtitle": 30, "promotional-text": 170, "description": 4000,
          "keywords": 100, "review-notes": 4000}
in_bytes = {"keywords", "review-notes"}
for path in sorted(pathlib.Path("listing").rglob("*.txt")):
    text = path.read_text(encoding="utf-8").strip()
    length = len(text.encode()) if path.stem in in_bytes else len(text)
    print(path, length, "OK" if length <= limits[path.stem] else "TOO LONG")
PY
```

Rules the texts follow, from Apple's
[review guidelines](https://developer.apple.com/app-store/review/guidelines/):

- The description says that the app needs a karaoke machine, and that it is unofficial.
- Names of karaoke machines are only in the description, to say what the app works with. They are not
  in the name, the subtitle or the keywords.
- They name no other mobile platform and no price.
- The notes for the reviewer say how to open the demo, because Apple has no machine.

## Pictures

| Device | Size | Folder |
|---|---|---|
| iPhone, 6.9 inches | 1260 × 2736 | `screenshots/<language>/iphone/` |
| iPad, 13 inches | 2752 × 2064 | `screenshots/<language>/ipad/` |

They show the real app in the simulators iPhone Air and iPad Pro 13-inch (M5), with the invented songs
of the demo. The demo's banner was hidden in a local build for the pictures, because a person with a
machine never sees it: the line with `_demobanner` in `webui/templates/layout.html`, removed and then
restored. To take them again:

- Set the clock with `xcrun simctl status_bar <device> override --time 9:41`.
- On the iPad, choose Full Screen Apps under Settings > Multitasking & Gestures. Otherwise a window
  handle shows in the corner.
- Remove the transparency channel, for example with `ffmpeg -i in.png -pix_fmt rgb24 out.png`.

## App information

| Field | Value |
|---|---|
| Bundle ID | `com.rrgmc.ckkaraoke` |
| Main language | English (U.S.) |
| Category | Music, and Entertainment as the second one |
| Price | Free |
| Countries | All except France, until its [encryption declaration](france/README.md) is accepted, and mainland China, which asks for more declarations |
| Website | <https://rrgmc.github.io/ck-karaoke/> |
| Support | <https://github.com/rrgmc/ck-karaoke/issues> |
| Privacy policy | <https://github.com/rrgmc/ck-karaoke/blob/master/docs/PRIVACY.md>, and [in Portuguese](https://github.com/rrgmc/ck-karaoke/blob/master/docs/PRIVACY.pt-BR.md) |

## Suggested answers

The owner gives these answers to Apple, and has to agree with each one.

| Form | Suggestion | Reason |
|---|---|---|
| App privacy | No data collected. | The app sends nothing to its author or to other companies. It talks only to the karaoke machine on the same network. |
| Age rating | No to every question. | The app has no such content of its own, no contact between people and no browser of its own. |
| Content rights | The owner decides. "Yes, and I have the rights" is the careful answer. | The app contains no songs of others. With a real machine it shows the titles, the artists and the current line of the lyrics that the machine sends. |
| Encryption | Standard algorithms other than Apple's, and not available in France. | The app has its own DES code, only to find the machine, and Go's cryptography library. See the [French declaration](france/README.md). |
| Sign-in for the reviewer | Not needed. | There are no accounts. |

These answers, the privacy text and the [French declaration](france/README.md)
rely on one thing: a copy from the App Store makes no request to the internet. So
the iOS apps are built without the
[check for newer versions](../../../docs/ARCHITECTURE.md#newer-versions).

Apple may ask for a video of the app with a real machine. Have a short one ready.
