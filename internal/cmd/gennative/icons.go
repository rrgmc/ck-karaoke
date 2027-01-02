package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The web page's icons. _icon.html has all of them but the folder, which the
// list of folders draws itself.
const (
	iconsTemplate  = "webui/templates/_icon.html"
	folderTemplate = "webui/templates/_rows.html"
)

const (
	// iconBox is the side of the square that every icon is drawn on.
	iconBox = 24
	// iconStroke is the width of every line. .icon in app.css has the same.
	iconStroke = "2.2"
)

// icon is one icon of the web page.
type icon struct {
	// name is the template's, such as star-on.
	name   string
	shapes []shape
}

// shape is one path. Circles and rectangles become paths, because Android
// draws nothing else.
type shape struct {
	path string
	// filled paints the inside. A filled shape is stroked as well, unless it
	// comes from the folder.
	filled  bool
	stroked bool
}

var (
	iconRule   = regexp.MustCompile(`(?m)^\{\{- (?:else )?if eq \. "([a-z-]+)"\}\}(.*)$`)
	folderRule = regexp.MustCompile(`<span class="folder-icon"[^>]*><svg viewBox="0 0 24 24"[^>]*>(.*?)</svg></span>`)
)

func readIcons(root string) ([]icon, error) {
	source, err := os.ReadFile(filepath.Join(root, iconsTemplate))
	if err != nil {
		return nil, err
	}
	icons, err := parseIcons(string(source))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", iconsTemplate, err)
	}
	source, err = os.ReadFile(filepath.Join(root, folderTemplate))
	if err != nil {
		return nil, err
	}
	match := folderRule.FindSubmatch(source)
	if match == nil {
		return nil, fmt.Errorf("%s: no folder icon", folderTemplate)
	}
	shapes, err := parseShapes(string(match[1]), false)
	if err != nil {
		return nil, fmt.Errorf("%s: folder: %w", folderTemplate, err)
	}
	return append(icons, icon{"folder", shapes}), nil
}

// parseIcons reads every branch of the _icon template. Anything that it does
// not know is an error and never skipped, so that an icon cannot lose a part
// without notice.
func parseIcons(source string) ([]icon, error) {
	if !strings.Contains(source, fmt.Sprintf(`<svg class="icon" viewBox="0 0 %d %[1]d"`, iconBox)) {
		return nil, fmt.Errorf("no svg element with the class icon and a box of %d", iconBox)
	}
	rules := iconRule.FindAllStringSubmatch(source, -1)
	if got := strings.Count(source, "if eq ."); got != len(rules) || got == 0 {
		return nil, fmt.Errorf("read %d of %d icons", len(rules), got)
	}
	var icons []icon
	for _, rule := range rules {
		shapes, err := parseShapes(rule[2], true)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rule[1], err)
		}
		icons = append(icons, icon{rule[1], shapes})
	}
	return icons, nil
}

// parseShapes reads the elements inside an <svg>. stroked tells whether the
// element itself strokes what is in it, as the class icon does.
func parseShapes(body string, stroked bool) ([]shape, error) {
	var shapes []shape
	// Whether each element that is still open fills what is in it.
	open := []bool{false}
	decoder := xml.NewDecoder(strings.NewReader(body))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.StartElement:
			filled, data, err := parseElement(token)
			if err != nil {
				return nil, err
			}
			filled = filled || open[len(open)-1]
			open = append(open, filled)
			if token.Name.Local == "g" {
				continue
			}
			if !filled && !stroked {
				return nil, fmt.Errorf("nothing paints %q", data)
			}
			shapes = append(shapes, shape{data, filled, stroked})
		default:
			return nil, fmt.Errorf("unexpected content in %q", body)
		}
	}
	if len(shapes) == 0 {
		return nil, errors.New("nothing is drawn")
	}
	return shapes, nil
}

// parseElement returns whether the element asks to be filled, and its outline
// as path data.
func parseElement(element xml.StartElement) (filled bool, data string, err error) {
	name := element.Name.Local
	sizes := map[string]float64{}
	for _, attr := range element.Attr {
		key, value := attr.Name.Local, attr.Value
		switch {
		case key == "class" && value == "icon-fill", key == "fill" && value == "currentColor":
			filled = true
		case name == "path" && key == "d":
			data = value
		case name == "circle" && strings.Contains(" cx cy r ", " "+key+" "),
			name == "rect" && strings.Contains(" x y width height rx ", " "+key+" "):
			if sizes[key], err = strconv.ParseFloat(value, 64); err != nil {
				return false, "", err
			}
		default:
			return false, "", fmt.Errorf("unknown %s=%q on <%s>", key, value, name)
		}
	}
	switch name {
	case "g":
		return filled, "", nil
	case "path":
		return filled, data, checkPath(data)
	case "circle":
		if len(sizes) != 3 {
			return false, "", errors.New("a circle needs cx, cy and r")
		}
		return filled, circlePath(sizes["cx"], sizes["cy"], sizes["r"]), nil
	case "rect":
		if len(sizes) != 5 {
			return false, "", errors.New("a rect needs x, y, width, height and rx")
		}
		return filled, rectPath(sizes["x"], sizes["y"], sizes["width"], sizes["height"], sizes["rx"]), nil
	}
	return false, "", fmt.Errorf("unknown element <%s>", name)
}

// circlePath draws a circle as two half turns, from its left edge and back.
func circlePath(cx, cy, r float64) string {
	return fmt.Sprintf("M%s %sa%[3]s %[3]s 0 1 0 %[4]s 0a%[3]s %[3]s 0 1 0 -%[4]s 0z",
		short(cx-r), short(cy), short(r), short(2*r))
}

// rectPath draws a rectangle with round corners, from the start of its top side.
func rectPath(x, y, width, height, r float64) string {
	w, h := short(width-2*r), short(height-2*r)
	return fmt.Sprintf("M%s %sh%[3]sa%[5]s %[5]s 0 0 1 %[5]s %[5]sv%[4]sa%[5]s %[5]s 0 0 1 -%[5]s %[5]sh-%[3]sa%[5]s %[5]s 0 0 1 -%[5]s -%[5]sv-%[4]sa%[5]s %[5]s 0 0 1 %[5]s -%[5]sz",
		short(x+r), short(y), w, h, short(r))
}

// short writes a number with at most three decimals and no zeros at its end.
func short(value float64) string {
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(value, 'f', 3, 64), "0"), ".")
}

var (
	pathStep   = regexp.MustCompile(`([A-Za-z])([^A-Za-z]*)`)
	pathNumber = regexp.MustCompile(`-?(?:\d+(?:\.\d+)?|\.\d+)`)
	// pathArguments is how many numbers each command takes.
	pathArguments = map[string]int{"m": 2, "l": 2, "h": 1, "v": 1, "c": 6, "s": 4, "q": 4, "t": 2, "a": 7, "z": 0}
)

// checkPath refuses path data that SVG and Android do not read alike. Android
// needs something between an arc's two flags and the number after them, where
// SVG lets them touch.
func checkPath(data string) error {
	steps := pathStep.FindAllStringSubmatch(data, -1)
	if len(steps) == 0 || !strings.EqualFold(data[:1], "m") {
		return fmt.Errorf("path data %q does not start with a move", data)
	}
	for _, step := range steps {
		command, rest := strings.ToLower(step[1]), step[2]
		count, known := pathArguments[command]
		numbers := pathNumber.FindAllString(rest, -1)
		if left := strings.Trim(pathNumber.ReplaceAllString(rest, ""), " ,"); !known || left != "" {
			return fmt.Errorf("path data %q has an unknown step %q", data, step[0])
		}
		if count == 0 && len(numbers) != 0 || count != 0 && (len(numbers) == 0 || len(numbers)%count != 0) {
			return fmt.Errorf("path data %q has the wrong count of numbers in %q", data, step[0])
		}
		if command != "a" {
			continue
		}
		for i, number := range numbers {
			if flag := i%count == 3 || i%count == 4; flag && number != "0" && number != "1" {
				return fmt.Errorf("path data %q has the arc flag %q", data, number)
			}
		}
	}
	return nil
}

// addIcons adds the image sets and the vector drawables.
func addIcons(files fileSet, icons []icon) {
	catalog := apple + "/Shared/Assets.xcassets"
	files.text(catalog+"/Contents.json", "{\n"+catalogInfo)
	for _, icon := range icons {
		set := catalog + "/" + icon.name + ".imageset"
		files.text(set+"/"+icon.name+".svg", iconSVG(icon))
		files.text(set+"/Contents.json", imageSet(icon.name))
		// A resource name takes letters, digits and underscores.
		name := "ic_" + strings.ReplaceAll(icon.name, "-", "_")
		files.text(android+"/main/res/drawable/"+name+".xml", iconVector(icon))
	}
}

// iconSVG draws an icon in black. The image set is a template, so the app's
// own color replaces it.
func iconSVG(icon icon) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%[1]d" viewBox="0 0 %[1]d %[1]d">`+"\n", iconBox)
	for _, shape := range icon.shapes {
		fill := "none"
		if shape.filled {
			fill = "#000000"
		}
		fmt.Fprintf(&b, `  <path d="%s" fill="%s"`, shape.path, fill)
		if shape.stroked {
			fmt.Fprintf(&b, ` stroke="#000000" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, iconStroke)
		}
		b.WriteString("/>\n")
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func imageSet(name string) string {
	return fmt.Sprintf(`{
  "images" : [
    {
      "filename" : "%s.svg",
      "idiom" : "universal"
    }
  ],
  "properties" : {
    "preserves-vector-representation" : true,
    "template-rendering-intent" : "template"
  },
%s`, name, catalogInfo)
}

// iconVector draws an icon in black. The caller tints it, as Compose's Icon
// does with the content color.
func iconVector(icon icon) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="utf-8"?>
<!-- %s from webui/templates. -->
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="%ddp"
    android:height="%[2]ddp"
    android:viewportWidth="%[2]d"
    android:viewportHeight="%[2]d">
`, written, iconBox)
	for _, shape := range icon.shapes {
		fmt.Fprintf(&b, "    <path\n        android:pathData=%q", shape.path)
		if shape.filled {
			b.WriteString("\n        android:fillColor=\"#FF000000\"")
		}
		if shape.stroked {
			fmt.Fprintf(&b, `
        android:strokeColor="#FF000000"
        android:strokeWidth="%s"
        android:strokeLineCap="round"
        android:strokeLineJoin="round"`, iconStroke)
		}
		b.WriteString(" />\n")
	}
	b.WriteString("</vector>\n")
	return b.String()
}
