// Command genicon renders the CK Karaoke icon to every raster the ports need.
//
//	go run ./internal/cmd/genicon
//
// Run it from the repository root. The artwork is in internal/appicon. The
// native apps' icons come from internal/cmd/gennative.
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

type target struct {
	path          string
	width, height int
	scale         float64 // artwork scale about the centre
	rgba          bool    // write 32-bit RGBA instead of 24-bit RGB
	ico           bool    // wrap the PNG in an ICO file
}

var targets = []target{
	{"ports/ios/CKKaraoke/Assets.xcassets/AppIcon.appiconset/icon-1024.png", 1024, 1024, 1.2, false, false},
	{"ports/desktop/build/appicon.png", 1024, 1024, 1.2, false, false},
	{"webui/static/icon-180.png", 180, 180, 1.2, false, false},
	{"webui/static/icon-192.png", 192, 192, 1.2, false, false},
	{"webui/static/icon-512.png", 512, 512, 1.2, false, false},
	// The repository's icon, where tools that list repositories look.
	{"docs/icon.png", 512, 512, 1.2, false, false},
	// Google Play asks for 32-bit PNGs: the app icon and the feature graphic.
	{"ports/android/play/icon-512.png", 512, 512, 1.2, true, false},
	{"ports/android/play/feature-graphic.png", 1024, 500, 1.1, true, false},
	// The queue manager's tray icon: Windows wants an ICO, the others a PNG.
	{"ports/queue-desktop/icon.png", 64, 64, 1.2, false, false},
	{"ports/queue-desktop/icon.ico", 64, 64, 1.2, false, true},
	// The configuration window's icon: Linux takes a PNG, and Windows takes
	// it from the executable's resources, which ports/queue-desktop/internal/winres
	// makes from the ICO.
	{"ports/queue-desktop/appicon.png", 256, 256, 1.2, false, false},
	{"ports/queue-desktop/appicon.ico", 256, 256, 1.2, false, true},
}

// queueTargets are CK Queue Remote's icons, on its own background.
// ports/desktop/package.sh --queue puts the desktop ones in place of CK
// Karaoke's; the iOS target names its own icon set in ports/ios/project.yml.
var queueTargets = []target{
	{"ports/ios/CKKaraoke/Assets.xcassets/AppIconQueue.appiconset/icon-1024.png", 1024, 1024, 1.2, false, false},
	{"ports/desktop/build/queue/appicon.png", 1024, 1024, 1.2, false, false},
	{"ports/desktop/build/queue/icon.ico", 256, 256, 1.2, false, true},
}

func main() {
	for _, set := range []struct {
		targets []target
		bg      appicon.Gradient
	}{{targets, appicon.Unit}, {queueTargets, appicon.Queue}} {
		for _, t := range set.targets {
			if err := write(t, set.bg); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Printf("wrote %s (%dx%d)\n", t.path, t.width, t.height)
		}
	}
}

func write(t target, bg appicon.Gradient) error {
	if err := os.MkdirAll(filepath.Dir(t.path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(t.path)
	if err != nil {
		return err
	}
	defer f.Close()
	img := appicon.Draw(t.width, t.height, t.scale, bg)
	switch {
	case t.rgba:
		return encodeRGBA(f, img)
	case t.ico:
		return encodeICO(f, img)
	}
	return png.Encode(f, img)
}

// encodeICO writes an ICO file holding one PNG image, which Windows reads
// since Vista.
func encodeICO(w io.Writer, img image.Image) error {
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		return err
	}
	size := img.Bounds().Dx()
	if size >= 256 {
		size = 0 // 0 means 256 in an ICO directory entry
	}
	header := []any{
		uint16(0), uint16(1), uint16(1), // reserved, type icon, one image
		uint8(size), uint8(size), uint8(0), uint8(0), // width, height, palette, reserved
		uint16(1), uint16(32), uint32(body.Len()), uint32(6 + 16), // planes, bits, bytes, offset
	}
	for _, v := range header {
		if err := binary.Write(w, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	_, err := w.Write(body.Bytes())
	return err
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

	// Width, height, bit depth 8 and colour type 6 (RGBA); compression,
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
