package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"

	"github.com/rrgmc/ck-karaoke/internal/appicon"
)

// appIcon is what differs between the two apps' icons.
type appIcon = appicon.Palette

// apps are the two apps. Their folders are the Xcode targets' names, and their
// flavors are those of ports/android.
var apps = []app{
	{folder: "CKKaraoke", flavor: "unit", accent: teal, icon: appicon.Unit},
	{folder: "CKQueueRemote", flavor: "queue", accent: amber, icon: appicon.Queue},
}

// iconScale sizes the artwork as in the other ports.
const iconScale = 1.2

// macSizes are the icon's sizes in points on macOS, each at 1x and 2x.
var macSizes = []int{16, 32, 128, 256, 512}

// addAppIcons adds the AppIcon set of each app, for iOS and macOS, and the
// parts of Android's adaptive launcher icon.
func addAppIcons(files fileSet) error {
	for _, app := range apps {
		set := apple + "/" + app.folder + "/App.xcassets/AppIcon.appiconset/"
		pictures := map[string]image.Image{"ios-1024.png": appicon.Draw(1024, 1024, iconScale, app.icon)}
		for _, points := range macSizes {
			for _, size := range []int{points, 2 * points} {
				if name := macPicture(size); pictures[name] == nil {
					pictures[name] = appicon.DrawMac(size, iconScale, app.icon)
				}
			}
		}
		for name, picture := range pictures {
			var b bytes.Buffer
			if err := png.Encode(&b, picture); err != nil {
				return err
			}
			files[set+name] = b.Bytes()
		}
		files.text(set+"Contents.json", appIconSet())
		drawables := android + "/" + app.flavor + "/res/drawable/ic_launcher_"
		files.text(drawables+"background.xml", appicon.AndroidBackground(app.icon, command))
		files.text(drawables+"foreground.xml", appicon.AndroidForeground(app.icon, command))
	}
	files.text(android+"/main/res/drawable/ic_launcher_monochrome.xml", appicon.AndroidMonochrome(command))
	for _, name := range []string{"ic_launcher", "ic_launcher_round"} {
		files.text(android+"/main/res/mipmap-anydpi/"+name+".xml", launcherIcon)
	}
	return nil
}

func macPicture(size int) string { return fmt.Sprintf("mac-%d.png", size) }

func appIconSet() string {
	var b strings.Builder
	b.WriteString(`{
  "images" : [
    {
      "filename" : "ios-1024.png",
      "idiom" : "universal",
      "platform" : "ios",
      "size" : "1024x1024"
    }`)
	for _, points := range macSizes {
		for scale := 1; scale <= 2; scale++ {
			fmt.Fprintf(&b, `,
    {
      "filename" : "%s",
      "idiom" : "mac",
      "scale" : "%dx",
      "size" : "%dx%[3]d"
    }`, macPicture(points*scale), scale, points)
		}
	}
	b.WriteString("\n  ],\n" + catalogInfo)
	return b.String()
}

// launcherIcon is complete without pictures for older systems, because
// Android 8 is the minimum. Android 13 tints the monochrome layer.
const launcherIcon = `<?xml version="1.0" encoding="utf-8"?>
<!-- ` + written + `. -->
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@drawable/ic_launcher_background" />
    <foreground android:drawable="@drawable/ic_launcher_foreground" />
    <monochrome android:drawable="@drawable/ic_launcher_monochrome" />
</adaptive-icon>
`
