package appicon

// Files are the vector files of the web-based ports and their contents, by path
// from the repository's root. gennative writes those of the native apps. Both Android apps share the foreground's shapes, but not its colors.
func Files() map[string]string {
	files := map[string]string{
		"assets/icon/icon.svg":        SVG(Unit),
		android("main", "monochrome"): AndroidMonochrome(genicon),
	}
	for flavor, p := range map[string]Palette{"main": Unit, "queue": Queue} {
		files[android(flavor, "background")] = AndroidBackground(p, genicon)
		files[android(flavor, "foreground")] = AndroidForeground(p, genicon)
	}
	return files
}

func android(flavor, layer string) string {
	return "ports/android/app/src/" + flavor + "/res/drawable/ic_launcher_" + layer + ".xml"
}
