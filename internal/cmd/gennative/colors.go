package main

import (
	"fmt"
	"strings"
)

// rgb is a color as 0xRRGGBB.
type rgb uint32

// namedColor is one color, with its value on a light and on a dark screen.
type namedColor struct {
	// name is the same in both projects, in camelCase.
	name        string
	light, dark rgb
	// purpose says what the color is for. It becomes the comment in Kotlin.
	purpose string
}

// A color is named by what it is for. "action" means that something can be
// pressed, and has the app's accent. "now" means that something is happening
// now or is a favorite, and is amber. KM Remote uses the same names.
//
// The light values are those of webui/static/app.css. A test compares them,
// and another holds every pair that the apps use to its contrast.

// sharedColors are the same in both apps.
var sharedColors = []namedColor{
	// The grounds. Each dark one that stands higher is lighter.
	{"screen", 0xFFFFFF, 0x0A0C14, "The ground of a screen."},
	{"surface", 0xF3F3FA, 0x171C2A, "A plain button, a field, a badge or a tile on the ground."},
	// The stylesheet's pressed gray is too dark for textDim as words.
	{"surfacePressed", 0xE5E4F0, 0x232A3B, "`surface` while it is pressed."},
	{"raised", 0xFFFFFF, 0x1B2131, "What stands above the screen: a sheet, a menu, a banner."},
	{"divider", 0xE6E5F0, 0x2C344A, "A line between rows, and the empty part of a bar or slider. It never carries meaning alone."},

	{"text", 0x17153B, 0xECEFF4, "Words."},
	{"textDim", 0x66647F, 0x8A92A4, "Words of less weight, and the mark on a plain button."},

	// The stylesheet's --fav-ink is too faint on the pressed tint, and its
	// --fav is 2:1 on white, where a mark needs 3:1. So now and nowMark are a
	// shade darker.
	{"now", 0x835A00, 0xFFC107, "This is happening now, in words: a switch that is on, a warning, a favorite."},
	{"nowMark", 0xB47500, 0xFFC107, "The same as a shape: the star, a folder, the part of the song that has played."},
	{"nowSoft", 0xFFF6DF, 0x33280A, "The tint behind a switch that is on, and the band above the favorites."},
	{"nowSoftPressed", 0xFDEAB8, 0x4A3A0E, "`nowSoft` while it is pressed."},
	{"nowFill", 0xF0A500, 0xFFC107, "A bright amber fill, always with `onNowFill` on it. As a mark on its own, use `nowMark`."},
	{"onNowFill", 0x000000, 0x241800, "Words and marks on `nowFill`."},

	{"alert", 0xB3261E, 0xFF6E6E, "A fault, or an action that removes something."},
	{"onAlert", 0xFFFFFF, 0x2B0707, "Words and marks on `alert` as a fill."},
	{"alertSoft", 0xFDECEB, 0x3D191C, "The tint behind a button that removes something, and behind the offline banner."},
	{"alertSoftPressed", 0xF8D2CF, 0x532326, "`alertSoft` while it is pressed."},

	// The stylesheet's green is too faint for words on a surface.
	{"good", 0x1D7A52, 0x57E79A, "It worked, or the unit answers."},
	{"goodSoft", 0xE2F4EA, 0x12351F, "The tint behind a badge that says so."},
}

// accentColors gives an app its accent. Both apps have the same names.
func accentColors(action, pressed, on, soft, softPressed, text [2]rgb) []namedColor {
	return []namedColor{
		{"action", action[0], action[1], "This can be pressed: the fill of the main button, the selected tab, a slider."},
		{"actionPressed", pressed[0], pressed[1], "`action` as a fill, while it is pressed."},
		{"onAction", on[0], on[1], "Words and marks on `action`."},
		{"actionSoft", soft[0], soft[1], "The tint behind every other button."},
		{"actionSoftPressed", softPressed[0], softPressed[1], "`actionSoft` while it is pressed."},
		{"actionText", text[0], text[1], "Words that can be pressed, and what stands on `actionSoft`."},
	}
}

var (
	// teal is CK Karaoke's accent.
	teal = accentColors(
		[2]rgb{0x0B7A70, 0x3FD6C6},
		[2]rgb{0x054A44, 0x8CEBE0},
		[2]rgb{0xFFFFFF, 0x04211E},
		[2]rgb{0xE0F5F2, 0x0E3531},
		[2]rgb{0xC0E7E1, 0x174B45},
		[2]rgb{0x075E56, 0x3FD6C6},
	)
	// amber is CK Queue Remote's accent. Its dark values are orange, which
	// keeps them apart from the yellow of now.
	amber = accentColors(
		[2]rgb{0xB45309, 0xFF9D57},
		[2]rgb{0x7C3606, 0xFFC499},
		[2]rgb{0xFFFFFF, 0x2A1200},
		[2]rgb{0xFDEBDD, 0x3F2411},
		[2]rgb{0xF9D3B8, 0x57341B},
		[2]rgb{0x8F4007, 0xFF9D57},
	)
)

const kotlinPackage = "com.rrgmc.ckkaraoke.theme"

// addColors adds the color sets and the Kotlin files. What differs between the
// apps goes to a place that only one of them builds, under the same name: a
// catalog of its own for an Xcode target, and a source set for a flavor.
func addColors(files fileSet) {
	for _, color := range sharedColors {
		files.text(apple+"/Shared/Assets.xcassets/"+color.name+".colorset/Contents.json", colorSet(color))
	}
	folder := "/kotlin/" + strings.ReplaceAll(kotlinPackage, ".", "/")
	for _, app := range apps {
		catalog := apple + "/" + app.folder + "/App.xcassets"
		files.text(catalog+"/Contents.json", "{\n"+catalogInfo)
		for _, color := range app.accent {
			files.text(catalog+"/"+color.name+".colorset/Contents.json", colorSet(color))
		}
		files.text(android+"/"+app.flavor+folder+"/Palettes.kt", kotlinPalettes(app.colors()))
	}
	files.text(android+"/main"+folder+"/Palette.kt", kotlinPalette(apps[0].colors()))

	// What Android draws before the first frame of Compose.
	screen := sharedColors[0]
	for values, value := range map[string]rgb{"values": screen.light, "values-night": screen.dark} {
		files.text(android+"/main/res/"+values+"/palette.xml", fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<!-- %s. The window's background before the first frame. -->
<resources>
    <color name="%s">#FF%06X</color>
</resources>
`, written, screen.name, value))
	}
}

// colors are the shared ones and the app's accent.
func (a app) colors() []namedColor {
	return append(append([]namedColor{}, sharedColors...), a.accent...)
}

func colorSet(color namedColor) string {
	return fmt.Sprintf(`{
  "colors" : [
    {
%s,
      "idiom" : "universal"
    },
    {
      "appearances" : [
        {
          "appearance" : "luminosity",
          "value" : "dark"
        }
      ],
%s,
      "idiom" : "universal"
    }
  ],
%s`, components(color.light), components(color.dark), catalogInfo)
}

func components(value rgb) string {
	return fmt.Sprintf(`      "color" : {
        "color-space" : "srgb",
        "components" : {
          "alpha" : "1.000",
          "blue" : "0x%02X",
          "green" : "0x%02X",
          "red" : "0x%02X"
        }
      }`, value&0xFF, value>>8&0xFF, value>>16)
}

const kotlinHead = "// " + written + ".\n\npackage " + kotlinPackage + "\n\nimport androidx.compose.ui.graphics.Color\n\n"

// kotlinPalette writes the class that both flavors fill.
func kotlinPalette(colors []namedColor) string {
	var b strings.Builder
	b.WriteString(kotlinHead + "/** The app's colors, named by what they are for. Each flavor has its LightPalette and DarkPalette. */\nclass Palette(\n")
	for _, color := range colors {
		fmt.Fprintf(&b, "    /** %s */\n    val %s: Color,\n", color.purpose, color.name)
	}
	b.WriteString(")\n")
	return b.String()
}

func kotlinPalettes(colors []namedColor) string {
	var b strings.Builder
	b.WriteString(kotlinHead)
	for i, set := range []string{"LightPalette", "DarkPalette"} {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "val %s = Palette(\n", set)
		for _, color := range colors {
			value := []rgb{color.light, color.dark}[i]
			fmt.Fprintf(&b, "    %s = Color(0xFF%06X),\n", color.name, value)
		}
		b.WriteString(")\n")
	}
	return b.String()
}
