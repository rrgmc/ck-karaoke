// Package appicon holds the apps' icon: a stage microphone, and the sound waves
// around its head as colored rings. It draws the icon as a raster (Draw) and
// writes it as vectors (SVG and the Android functions) from one set of numbers.
// The commands genicon and gennative write the files.
//
// All shapes live on Android's 108-unit adaptive-icon canvas, where only a
// circle of 66 units at the center is sure to survive the launcher's mask. The
// microphone stays inside it. Other platforms crop far less, so their rasters
// scale the artwork up about its center.
package appicon

import (
	"image/color"
	"math"
)

// Canvas is the side of the square that the artwork is drawn on.
const Canvas = 108.0

const center = Canvas / 2

// tones are the two ends of a gradient, from the top left to the bottom right.
type tones struct{ from, to color.NRGBA }

// Palette is the colors of one app's icon.
type Palette struct {
	ground, outer, inner tones
	pale                 color.NRGBA // the shaded side of the microphone
	collar, button       color.NRGBA
}

var (
	// Unit is CK Karaoke's palette: indigo to teal.
	Unit = Palette{
		ground: tones{rgb(0x3730A3), rgb(0x221C6B)},
		outer:  tones{rgb(0x2A6FC4), rgb(0x2B4FC0)},
		inner:  tones{rgb(0x2DD4BF), rgb(0x0FA89A)},
		pale:   rgb(0xC9D3F5),
		collar: rgb(0x3730A3),
		button: rgb(0x0FA89A),
	}
	// Queue is CK Queue Remote's palette: rose to amber, so the two apps are
	// told apart on one home screen.
	Queue = Palette{
		ground: tones{rgb(0x9F1239), rgb(0x6B0F2C)},
		outer:  tones{rgb(0xDB4A3A), rgb(0xC2264A)},
		inner:  tones{rgb(0xF9B234), rgb(0xE07A12)},
		pale:   rgb(0xF8D9CF),
		collar: rgb(0x9F1239),
		button: rgb(0xE07A12),
	}
)

var (
	white  = rgb(0xFFFFFF)
	shadow = rgb(0x07062A)
)

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

// The microphone in its own coordinates: the origin is the center of its head,
// and the handle points down the y axis.
const (
	headR = 15.5

	// The handle narrows from a circle inside the head to its rounded end. It
	// is drawn from handleCut down, where the collar hides the cut.
	handleTopY = 8.0
	handleTopR = 9.0
	handleEndY = 41.3
	handleEndR = 6.2
	handleCut  = 11.0

	collarY     = 11.0 // the middle of the collar
	collarHalfW = 13.6
	collarHalfH = 2.8

	buttonTop    = 23.6 // centers of the button's two round ends
	buttonBottom = 26.8
	buttonR      = 2.6

	// The lines of the grille cross the head on both diagonals.
	grilleStep    = 5.6 // along the x axis
	grilleWidth   = 1.0
	grilleOpacity = 0.2
)

// tilt turns the microphone so that its handle points to the bottom left.
const tilt = 40.0 // degrees

// The rings have their center at the microphone's head.
const (
	innerR = 28.0
	outerR = 44.0
)

// headX and headY put the two ends of the microphone equally far from the
// canvas's center.
var (
	headX = center + (handleEndY+handleEndR-headR)/2*math.Sin(tilt*math.Pi/180)
	headY = center - (handleEndY+handleEndR-headR)/2*math.Cos(tilt*math.Pi/180)
)

// A drop is the soft shadow that a layer casts on the one below: how far down
// it falls, the deviation of its blur, and its strength.
type drop struct{ dy, blur, opacity float64 }

var (
	ringDrop = drop{0.8, 2.2, 0.4}
	micDrop  = drop{1.3, 1.7, 0.4}
)

// at is the shadow's opacity at a distance from the edge of the shape that
// casts it; the distance is negative inside the shape.
func (d drop) at(distance float64) float64 {
	return d.opacity * math.Erfc(distance/(d.blur*math.Sqrt2)) / 2
}

// The microphone's shading: a light on the head, and a side of the handle away
// from the light. The head turns from white to headMid at headMidAt, and to the
// pale color at the gradient's edge.
const (
	lightX    = -0.24 * headR
	lightY    = -0.4 * headR
	lightR    = 1.6 * headR
	headMidAt = 0.55
)

var headMid = rgb(0xF1F4FE)
