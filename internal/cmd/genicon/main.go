// Command genicon writes the CK Karaoke icon in every file the ports need: the
// rasters, the SVG source and the Android drawables.
//
//	go run ./internal/cmd/genicon
//
// Run it from the repository root. The artwork is in internal/appicon, and the
// native apps' icons come from internal/cmd/gennative. Then run
// go generate in ports/queue-desktop, which puts the icon into the Windows
// resources of the tray app.
package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"

	"github.com/rrgmc/ck-karaoke/internal/appicon"
)

// A target is one raster file.
type target struct {
	path          string
	width, height int
	scale         float64 // artwork scale about the center
	rgba          bool    // write 32-bit RGBA instead of 24-bit RGB
}

var targets = []target{
	{"ports/ios/CKKaraoke/Assets.xcassets/AppIcon.appiconset/icon-1024.png", 1024, 1024, 1.2, false},
	{"ports/desktop/build/appicon.png", 1024, 1024, 1.2, false},
	{"webui/static/icon-180.png", 180, 180, 1.2, false},
	{"webui/static/icon-192.png", 192, 192, 1.2, false},
	{"webui/static/icon-512.png", 512, 512, 1.2, false},
	// The repository's icon, where tools that list repositories look.
	{"docs/icon.png", 512, 512, 1.2, false},
	// Google Play asks for 32-bit PNGs: the app icon and the feature graphic.
	{"ports/android/play/icon-512.png", 512, 512, 1.2, true},
	{"ports/android/play/feature-graphic.png", 1024, 500, 1.1, true},
	// The queue manager's tray icon on macOS and Linux.
	{"ports/queue-desktop/icon.png", 64, 64, 1.2, false},
	// The configuration window's icon on Linux.
	{"ports/queue-desktop/appicon.png", 256, 256, 1.2, false},
}

// icos are Windows' icon files.
var icos = []string{
	"ports/desktop/build/windows/icon.ico",
	// The queue manager's tray icon.
	"ports/queue-desktop/icon.ico",
	// The queue manager's executable and window, through its resources, which
	// ports/queue-desktop/internal/winres makes from this file.
	"ports/queue-desktop/appicon.ico",
}

// queueTargets and queueICOs are CK Queue Remote's icons, in its own colors.
// ports/desktop/package.sh --queue puts the desktop ones in place of CK
// Karaoke's; the iOS target names its own icon set in ports/ios/project.yml.
var (
	queueTargets = []target{
		{"ports/ios/CKKaraoke/Assets.xcassets/AppIconQueue.appiconset/icon-1024.png", 1024, 1024, 1.2, false},
		{"ports/desktop/build/queue/appicon.png", 1024, 1024, 1.2, false},
	}
	queueICOs = []string{"ports/desktop/build/queue/icon.ico"}
)

// icoSizes are the pictures in each ICO file, for the places and the display
// scales of Windows.
var icoSizes = []int{256, 128, 64, 48, 40, 32, 24, 20, 16}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	for path, text := range appicon.Files() {
		if err := write(path, []byte(text)); err != nil {
			return err
		}
	}
	for _, app := range []struct {
		targets []target
		icos    []string
		palette appicon.Palette
	}{{targets, icos, appicon.Unit}, {queueTargets, queueICOs, appicon.Queue}} {
		for _, t := range app.targets {
			var b bytes.Buffer
			img := appicon.Draw(t.width, t.height, t.scale, app.palette)
			encode := func(w io.Writer, img *image.NRGBA) error { return png.Encode(w, img) }
			if t.rgba {
				encode = encodeRGBA
			}
			if err := encode(&b, img); err != nil {
				return err
			}
			if err := write(t.path, b.Bytes()); err != nil {
				return err
			}
		}
		ico, err := encodeICO(app.palette)
		if err != nil {
			return err
		}
		for _, path := range app.icos {
			if err := write(path, ico); err != nil {
				return err
			}
		}
	}
	return nil
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}

// encodeICO makes an ICO file of PNG pictures, which Windows reads since Vista.
func encodeICO(p appicon.Palette) ([]byte, error) {
	var directory, pictures bytes.Buffer
	// Reserved, type icon, number of pictures.
	fields := []any{uint16(0), uint16(1), uint16(len(icoSizes))}
	for _, size := range icoSizes {
		start := pictures.Len()
		if err := png.Encode(&pictures, appicon.Draw(size, size, 1.2, p)); err != nil {
			return nil, err
		}
		side := uint8(size % 256) // 0 means 256
		fields = append(fields,
			side, side, uint8(0), uint8(0), // width, height, palette, reserved
			uint16(1), uint16(32), // planes, bits
			uint32(pictures.Len()-start), uint32(6+16*len(icoSizes)+start)) // bytes, offset
	}
	for _, v := range fields {
		if err := binary.Write(&directory, binary.LittleEndian, v); err != nil {
			return nil, err
		}
	}
	return append(directory.Bytes(), pictures.Bytes()...), nil
}

// encodeRGBA writes img as an 8-bit RGBA PNG. image/png writes a fully opaque
// image as RGB, with no alpha channel.
func encodeRGBA(w io.Writer, img *image.NRGBA) error {
	b := img.Bounds()
	var raw bytes.Buffer
	for y := b.Min.Y; y < b.Max.Y; y++ {
		raw.WriteByte(0) // filter type: none
		i := img.PixOffset(b.Min.X, y)
		raw.Write(img.Pix[i : i+4*b.Dx()])
	}
	var idat bytes.Buffer
	zw := zlib.NewWriter(&idat)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}

	// Width, height, bit depth 8 and color type 6 (RGBA); compression,
	// filter and interlace methods stay 0.
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], uint32(b.Dx()))
	binary.BigEndian.PutUint32(ihdr[4:], uint32(b.Dy()))
	ihdr[8], ihdr[9] = 8, 6

	if _, err := io.WriteString(w, "\x89PNG\r\n\x1a\n"); err != nil {
		return err
	}
	for _, c := range []struct {
		name string
		data []byte
	}{{"IHDR", ihdr}, {"IDAT", idat.Bytes()}, {"IEND", nil}} {
		if err := writeChunk(w, c.name, c.data); err != nil {
			return err
		}
	}
	return nil
}

// writeChunk writes one PNG chunk: length, name, data and CRC.
func writeChunk(w io.Writer, name string, data []byte) error {
	var head [8]byte
	binary.BigEndian.PutUint32(head[:4], uint32(len(data)))
	copy(head[4:], name)
	crc := crc32.NewIEEE()
	crc.Write(head[4:])
	crc.Write(data)
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc.Sum32())
	for _, p := range [][]byte{head[:], data, tail[:]} {
		if _, err := w.Write(p); err != nil {
			return err
		}
	}
	return nil
}
