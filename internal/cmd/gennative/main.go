// Command gennative writes the files that the native apps take from the Go
// code: their icons, their colors, their app icons, and the types and methods
// that they call the Go core with.
//
//	go run ./internal/cmd/gennative           # write them
//	go run ./internal/cmd/gennative -check    # fail when a committed file is out of date
//
// Run it from the repository root. The projects commit the output, because
// neither Xcode nor Gradle runs this command. CI runs -check.
//
// Each kind of output has a file of its own here, and adds its files to one
// set. Writing, checking and removing old files work on that set.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	apple   = "ports/apple"
	android = "ports/android-native/app/src"
)

// written marks a text file as this command's own. Only a file with this mark
// is removed from a folder that other files share.
const (
	command = "internal/cmd/gennative"
	written = "Written by " + command
)

// app is one of the two apps that come from the same sources.
type app struct {
	// folder is the app's own folder under ports/apple.
	folder string
	// flavor is the app's Gradle flavor.
	flavor string
	accent []namedColor
	icon   appIcon
}

// fileSet is every file to write, by its slash-separated path in the repository.
type fileSet map[string][]byte

func (f fileSet) text(name, content string) { f[name] = []byte(content) }

func main() {
	check := flag.Bool("check", false, "write nothing, and fail when a committed file is out of date")
	flag.Parse()
	if err := run(*check); err != nil {
		fmt.Fprintln(os.Stderr, "gennative:", err)
		os.Exit(1)
	}
}

func run(check bool) error {
	files, err := generate(".")
	if err != nil {
		return err
	}
	if check {
		if err := checkAll(".", files); err != nil {
			return err
		}
		fmt.Printf("gennative: %d files are up to date\n", len(files))
		return nil
	}
	changed, err := writeAll(".", files)
	if err != nil {
		return err
	}
	fmt.Printf("gennative: %d files, %d changed\n", len(files), changed)
	return nil
}

// generate makes every file from the sources below root.
func generate(root string) (fileSet, error) {
	files := fileSet{}
	icons, err := readIcons(root)
	if err != nil {
		return nil, err
	}
	addIcons(files, icons)
	addColors(files)
	if err := addAppIcons(files); err != nil {
		return nil, err
	}
	api, err := readAPI(root)
	if err != nil {
		return nil, err
	}
	if err := addSteps(files, api); err != nil {
		return nil, err
	}
	addSwift(files, api)
	addKotlin(files, api)
	return files, nil
}

// writeAll writes what differs, removes the files that are no longer
// generated, and returns how many files it touched.
func writeAll(root string, files fileSet) (int, error) {
	old, err := strays(root, files)
	if err != nil {
		return 0, err
	}
	for _, name := range old {
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			return 0, err
		}
		// The folder of an icon or a color that is gone. It stays when
		// something else is in it.
		_ = os.Remove(filepath.Join(root, path.Dir(name)))
	}
	changed := len(old)
	for name, content := range files {
		file := filepath.Join(root, name)
		if old, err := os.ReadFile(file); err == nil && same(name, old, content) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return changed, err
		}
		if err := os.WriteFile(file, content, 0o644); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

// checkAll compares the files below root with what they should be.
func checkAll(root string, files fileSet) error {
	var faults []string
	old, err := strays(root, files)
	if err != nil {
		return err
	}
	for _, name := range old {
		faults = append(faults, name+" is not generated any more")
	}
	for name, content := range files {
		old, err := os.ReadFile(filepath.Join(root, name))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			faults = append(faults, name+" is missing")
		case err != nil:
			return err
		case !same(name, old, content):
			faults = append(faults, name+" differs")
		}
	}
	if len(faults) == 0 {
		return nil
	}
	slices.Sort(faults)
	return fmt.Errorf("generated files are out of date:\n  %s\nrun go run ./internal/cmd/gennative and commit what it writes",
		strings.Join(faults, "\n  "))
}

// strays finds the files that this command wrote and no longer writes. An
// asset catalog with a generated file is all generated. In any other folder
// with one, only the files with the mark count.
func strays(root string, files fileSet) ([]string, error) {
	folders := map[string]bool{}
	for name := range files {
		if catalog, _, ok := strings.Cut(name, ".xcassets/"); ok {
			folders[catalog+".xcassets"] = true
		} else {
			folders[path.Dir(name)] = true
		}
	}
	var found []string
	for folder := range folders {
		catalog := strings.HasSuffix(folder, ".xcassets")
		err := filepath.WalkDir(filepath.Join(root, folder), func(file string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, file)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(rel)
			if entry.IsDir() {
				if name != folder && !catalog {
					return fs.SkipDir
				}
				return nil
			}
			if _, ok := files[name]; ok || entry.Name() == ".DS_Store" {
				return nil
			}
			if !catalog {
				content, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				if !bytes.Contains(content, []byte(written)) {
					return nil
				}
			}
			found = append(found, name)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(found)
	return found, nil
}

// same compares a file's old and new content. Two pictures are the same when
// no channel differs by more than one step: processors round the drawing
// differently, and Go versions compress differently.
func same(name string, old, content []byte) bool {
	// A checkout on Windows may have other line ends.
	if path.Ext(name) != ".png" {
		return bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), content)
	}
	if bytes.Equal(old, content) {
		return true
	}
	one, err := png.Decode(bytes.NewReader(old))
	if err != nil {
		return false
	}
	other, err := png.Decode(bytes.NewReader(content))
	return err == nil && samePicture(one, other)
}

func samePicture(one, other image.Image) bool {
	if one.Bounds() != other.Bounds() {
		return false
	}
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
	b := one.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := color.NRGBAModel.Convert(one.At(x, y)).(color.NRGBA)
			q := color.NRGBAModel.Convert(other.At(x, y)).(color.NRGBA)
			if !near(p.R, q.R) || !near(p.G, q.G) || !near(p.B, q.B) || !near(p.A, q.A) {
				return false
			}
		}
	}
	return true
}

// catalogInfo ends every Contents.json of an asset catalog.
const catalogInfo = `  "info" : {
    "author" : "gennative",
    "version" : 1
  }
}
`
