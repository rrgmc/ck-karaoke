// Package appicon holds the apps' icon: its geometry, its backgrounds and the
// code that draws it. The commands genicon and gennative write the files.
//
// The geometry is the same as assets/icon/icon.svg and the Android vector
// drawables in ports/android/app/src/main/res/drawable; change all three
// together. TestPathsMatchTheSources compares them.
//
// All shapes live on Android's 108-unit adaptive-icon canvas, where only the
// central 72 units are guaranteed to survive the launcher's mask. Other
// platforms crop far less, so their rasters scale the artwork up about its
// center.
package appicon

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

const canvas = 108

// Gradient is a background, from its top-left to its bottom-right color.
type Gradient struct{ From, To color.NRGBA }

var (
	// Unit is CK Karaoke's background: indigo to teal.
	Unit = Gradient{color.NRGBA{0x37, 0x30, 0xA3, 0xFF}, color.NRGBA{0x0D, 0x94, 0x88, 0xFF}}
	// Queue is CK Queue Remote's background: amber to rose, as in
	// ports/android/app/src/queue/res/drawable/ic_launcher_background.xml.
	Queue = Gradient{color.NRGBA{0xB4, 0x53, 0x09, 0xFF}, color.NRGBA{0xBE, 0x12, 0x3C, 0xFF}}
)

// stroke is the width of every line in the artwork.
const stroke = 4

// The microphone.
const (
	micX       = 54.0
	headTop    = 40.0 // center of the head's upper cap
	headBottom = 48.0 // center of the head's lower cap
	headRadius = 10.0
	cradleY    = 48.0
	cradleR    = 16.0
	stemTop    = 64.0
	stemBottom = 76.0
	baseHalf   = 10.0
)

// The sound waves: arcs about (micX, waveY) on both sides.
const (
	waveY     = 44.0
	waveSpan  = 40 * math.Pi / 180 // half-angle of each arc
	waveInner = 26.0
	waveOuter = 33.0
)

// Canvas is the side of the square that Paths draws on.
const Canvas = canvas

// Paths returns the artwork as SVG path data on the canvas: the microphone's
// head, which is filled, and the lines, which are stroked in Stroke's width
// with round caps.
func Paths() (head, mic, waves string) {
	head = fmt.Sprintf("M%v,%v A%[3]v,%[3]v 0 0 1 %[4]v,%[2]v V%[5]v A%[3]v,%[3]v 0 0 1 %[1]v,%[5]v Z",
		micX-headRadius, headTop, headRadius, micX+headRadius, headBottom)
	mic = fmt.Sprintf("M%v,%v A%[3]v,%[3]v 0 0 0 %[4]v,%[2]v M%[5]v,%[6]v V%[7]v M%[8]v,%[7]v H%[9]v",
		micX-cradleR, cradleY, cradleR, micX+cradleR, micX, stemTop, stemBottom, micX-baseHalf, micX+baseHalf)
	for _, side := range []struct {
		sign  float64
		sweep int
	}{{1, 1}, {-1, 0}} {
		for _, r := range []float64{waveInner, waveOuter} {
			x, dy := micX+side.sign*r*math.Cos(waveSpan), r*math.Sin(waveSpan)
			if waves != "" {
				waves += " "
			}
			waves += fmt.Sprintf("M%.2f,%.2f A%[3]v,%[3]v 0 0 %[4]d %.2[1]f,%.2[5]f", x, waveY-dy, r, side.sweep, waveY+dy)
		}
	}
	return head, mic, waves
}

// Stroke is the width of every line in Paths.
const Stroke = stroke

// samples per axis, for anti-aliasing.
const samples = 4

// Draw covers the whole image with the background and puts the artwork at its
// center, sized by the image's height. The result is fully opaque: an iOS app
// icon may not have transparency.
func Draw(width, height int, scale float64, bg Gradient) *image.NRGBA {
	unit := float64(canvas) / float64(height)
	aspect := float64(width) / float64(height)
	const c = canvas / 2.0
	cx := c * aspect
	return sample(width, height, bg, func(px, py float64) (float64, bool, bool) {
		x, y := px*unit, py*unit
		// Map the sample back into artwork space.
		return (x/aspect + y) / (2 * canvas), true, foreground(c+(x-cx)/scale, c+(y-c)/scale)
	})
}

// The plate of a macOS icon, as parts of the image's side: Apple's template
// has a rounded square of 824 points with a radius of 185.4 on 1024.
const (
	plateHalf   = 412.0 / 1024
	plateRadius = 185.4 / 1024
)

// DrawMac draws the icon in the shape that macOS expects: a rounded square
// with a transparent margin, which the system does not add by itself.
func DrawMac(size int, scale float64, bg Gradient) *image.NRGBA {
	return sample(size, size, bg, func(px, py float64) (float64, bool, bool) {
		// From the image's center, in parts of its side.
		x, y := px/float64(size)-0.5, py/float64(size)-0.5
		const inner = plateHalf - plateRadius
		dx, dy := math.Max(math.Abs(x)-inner, 0), math.Max(math.Abs(y)-inner, 0)
		if math.Hypot(dx, dy) > plateRadius {
			return 0, false, false
		}
		u, v := x/(2*plateHalf), y/(2*plateHalf)
		const c = canvas / 2.0
		return (u + v + 1) / 2, true, foreground(c+u*canvas/scale, c+v*canvas/scale)
	})
}

// sample draws an image from a function of a point in it: how far along the
// gradient the point is, whether the background covers it, and whether the
// white artwork does.
func sample(width, height int, bg Gradient, at func(px, py float64) (t float64, inside, white bool)) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	row := func(py int) {
		for px := range width {
			var inside, covered, t float64
			for sy := range samples {
				for sx := range samples {
					st, in, white := at(float64(px)+(float64(sx)+0.5)/samples, float64(py)+(float64(sy)+0.5)/samples)
					if !in {
						continue
					}
					inside++
					t += st
					if white {
						covered++
					}
				}
			}
			if inside == 0 {
				continue
			}
			a, t := covered/inside, t/inside
			img.SetNRGBA(px, py, color.NRGBA{
				R: blend(lerp(bg.From.R, bg.To.R, t), a),
				G: blend(lerp(bg.From.G, bg.To.G, t), a),
				B: blend(lerp(bg.From.B, bg.To.B, t), a),
				A: uint8(math.Round(255 * inside / (samples * samples))),
			})
		}
	}
	workers := runtime.GOMAXPROCS(0)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for py := w; py < height; py += workers {
				row(py)
			}
		})
	}
	wg.Wait()
	return img
}

// blend mixes a background channel towards white by coverage.
func blend(under, a float64) uint8 {
	v := under*(1-a) + 255*a
	return uint8(math.Round(math.Max(0, math.Min(255, v))))
}

func lerp(a, b uint8, t float64) float64 {
	return float64(a) + (float64(b)-float64(a))*t
}

// foreground reports whether a point in artwork space is white.
func foreground(x, y float64) bool {
	const half = stroke / 2.0
	switch {
	// Head: a capsule.
	case segment(x, y, micX, headTop, micX, headBottom) <= headRadius:
		return true
	// Cradle: the lower half of a circle.
	case y >= cradleY && math.Abs(math.Hypot(x-micX, y-cradleY)-cradleR) <= half:
		return true
	// Ends of the cradle, rounded.
	case math.Hypot(x-(micX-cradleR), y-cradleY) <= half,
		math.Hypot(x-(micX+cradleR), y-cradleY) <= half:
		return true
	// Stem and base.
	case segment(x, y, micX, stemTop, micX, stemBottom) <= half:
		return true
	case segment(x, y, micX-baseHalf, stemBottom, micX+baseHalf, stemBottom) <= half:
		return true
	}
	for _, r := range []float64{waveInner, waveOuter} {
		if arc(x, y, r, half) {
			return true
		}
	}
	return false
}

// arc reports whether a point lies on either wave arc of radius r, caps
// included.
func arc(x, y, r, half float64) bool {
	dx, dy := x-micX, y-waveY
	angle := math.Atan2(dy, math.Abs(dx)) // mirrored: both sides at once
	if math.Abs(angle) <= waveSpan && math.Abs(math.Hypot(dx, dy)-r) <= half {
		return true
	}
	for _, s := range []float64{-1, 1} {
		ex := r * math.Cos(waveSpan)
		ey := s * r * math.Sin(waveSpan)
		if math.Hypot(math.Abs(dx)-ex, dy-ey) <= half {
			return true
		}
	}
	return false
}

// segment is the distance from (x, y) to the segment (ax, ay)-(bx, by).
func segment(x, y, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	t := ((x-ax)*vx + (y-ay)*vy) / (vx*vx + vy*vy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(x-(ax+t*vx), y-(ay+t*vy))
}
