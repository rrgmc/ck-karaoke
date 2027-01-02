package appicon

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
)

// samples per axis, for anti-aliasing.
const samples = 4

// plainSize is the largest image, in pixels, that leaves out the shadows and the
// grille: they would only blur the microphone's shape.
const plainSize = 64

// Draw covers the whole image with the ground and puts the artwork at its
// center, sized by the image's height. The result is fully opaque: an iOS app
// icon may not have transparency.
func Draw(width, height int, scale float64, p Palette) *image.NRGBA {
	unit := Canvas / float64(height)
	aspect := float64(width) / float64(height)
	return p.sample(width, height, height > plainSize, func(px, py float64) place {
		x, y := px*unit, py*unit
		return place{
			inside: true,
			ground: (x/aspect + y) / (2 * Canvas),
			x:      center + (x-center*aspect)/scale,
			y:      center + (y-center)/scale,
		}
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
func DrawMac(size int, scale float64, p Palette) *image.NRGBA {
	return p.sample(size, size, size > plainSize, func(px, py float64) place {
		// From the image's center, in parts of its side.
		x, y := px/float64(size)-0.5, py/float64(size)-0.5
		const inner = plateHalf - plateRadius
		dx, dy := math.Max(math.Abs(x)-inner, 0), math.Max(math.Abs(y)-inner, 0)
		if math.Hypot(dx, dy) > plateRadius {
			return place{}
		}
		u, v := x/(2*plateHalf), y/(2*plateHalf)
		return place{
			inside: true,
			ground: (u + v + 1) / 2,
			x:      center + u*Canvas/scale,
			y:      center + v*Canvas/scale,
		}
	})
}

// A place is where a point of an image falls: whether the icon covers it, how
// far along the ground's gradient it is, and its point of the artwork.
type place struct {
	inside       bool
	ground, x, y float64
}

// sample draws an image from a function that finds the place of a point in it.
func (p Palette) sample(width, height int, detail bool, at func(px, py float64) place) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	row := func(py int) {
		for px := range width {
			var sum pixel
			var inside float64
			for sy := range samples {
				for sx := range samples {
					to := at(float64(px)+(float64(sx)+0.5)/samples, float64(py)+(float64(sy)+0.5)/samples)
					if !to.inside {
						continue
					}
					inside++
					c := opaque(p.ground, to.ground)
					p.paint(&c, to.x, to.y, detail)
					for i := range sum {
						sum[i] += c[i]
					}
				}
			}
			if inside == 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{
				channel(sum[0] / inside), channel(sum[1] / inside), channel(sum[2] / inside),
				channel(255 * inside / (samples * samples)),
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

// paint puts the rings and the microphone over c at a point of the artwork.
func (p Palette) paint(c *pixel, x, y float64, detail bool) {
	dx, dy := x-headX, y-headY
	for _, ring := range []struct {
		r float64
		t tones
	}{{outerR, p.outer}, {innerR, p.inner}} {
		if math.Hypot(dx, dy) <= ring.r {
			*c = opaque(ring.t, (dx+dy)/(4*ring.r)+0.5)
		} else if detail {
			c.over(shadow, ringDrop.at(math.Hypot(dx, dy-ringDrop.dy)-ring.r))
		}
	}

	if detail {
		c.over(shadow, micDrop.at(micDistance(untilt(dx, dy-micDrop.dy))))
	}
	u, v := untilt(dx, dy)
	if math.Hypot(u, v) <= headR {
		t := math.Min(1, math.Hypot(u-lightX, v-lightY)/lightR)
		if t <= headMidAt {
			*c = opaque(tones{white, headMid}, t/headMidAt)
		} else {
			*c = opaque(tones{headMid, p.pale}, (t-headMidAt)/(1-headMidAt))
		}
		if detail && onGrille(u, v) {
			c.over(p.collar, grilleOpacity)
		}
	}
	if v >= handleCut && handleDistance(u, v) <= 0 {
		*c = opaque(tones{white, p.pale}, u/(2*handleTopR)+0.5)
	}
	if segment(u, v, 0, buttonTop, 0, buttonBottom) <= buttonR {
		*c = opaque(tones{p.button, p.button}, 0)
	}
	if collarDistance(u, v) <= 0 {
		*c = opaque(tones{p.collar, p.collar}, 0)
	}
}

// untilt turns an offset from the head's center into the microphone's own
// coordinates.
func untilt(dx, dy float64) (u, v float64) {
	sin, cos := math.Sincos(tilt * math.Pi / 180)
	return dx*cos + dy*sin, dy*cos - dx*sin
}

func onGrille(u, v float64) bool {
	for _, k := range []float64{u - v, u + v} {
		if math.Abs(k-grilleStep*math.Round(k/grilleStep)) <= grilleWidth/2*math.Sqrt2 {
			return true
		}
	}
	return false
}

// micDistance is the distance to the microphone's outline, negative inside.
func micDistance(u, v float64) float64 {
	return min(math.Hypot(u, v)-headR, handleDistance(u, v), collarDistance(u, v))
}

func collarDistance(u, v float64) float64 {
	const inner = collarHalfW - collarHalfH
	return segment(u, v, -inner, collarY, inner, collarY) - collarHalfH
}

// handleDistance is the distance to the outline of two circles and the lines
// that touch both.
func handleDistance(u, v float64) float64 {
	u, v = math.Abs(u), v-handleTopY
	sin, cos := handleSlope()
	switch k := v*cos - u*sin; {
	case k < 0:
		return math.Hypot(u, v) - handleTopR
	case k > (handleEndY-handleTopY)*cos:
		return math.Hypot(u, v-(handleEndY-handleTopY)) - handleEndR
	}
	return u*cos + v*sin - handleTopR
}

// handleSlope is the angle between the handle's sides and its axis.
func handleSlope() (sin, cos float64) {
	sin = (handleTopR - handleEndR) / (handleEndY - handleTopY)
	return sin, math.Sqrt(1 - sin*sin)
}

// segment is the distance from (x, y) to the segment (ax, ay)-(bx, by).
func segment(x, y, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	t := ((x-ax)*vx + (y-ay)*vy) / (vx*vx + vy*vy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(x-(ax+t*vx), y-(ay+t*vy))
}

// A pixel is a color under construction: red, green and blue from 0 to 255.
type pixel [3]float64

// opaque is the color at t, from 0 to 1, along a gradient.
func opaque(g tones, t float64) pixel {
	t = math.Max(0, math.Min(1, t))
	return pixel{lerp(g.from.R, g.to.R, t), lerp(g.from.G, g.to.G, t), lerp(g.from.B, g.to.B, t)}
}

// over mixes a color into the pixel.
func (p *pixel) over(c color.NRGBA, opacity float64) {
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		p[i] += (float64(v) - p[i]) * opacity
	}
}

func lerp(a, b uint8, t float64) float64 {
	return float64(a) + (float64(b)-float64(a))*t
}

func channel(v float64) uint8 {
	return uint8(math.Round(math.Max(0, math.Min(255, v))))
}
