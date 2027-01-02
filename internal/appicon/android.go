package appicon

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// argb is a color as Android writes it, with the opacity first.
func argb(c color.NRGBA, opacity float64) string {
	return fmt.Sprintf("#%02X%02X%02X%02X", channel(255*opacity), c.R, c.G, c.B)
}

func androidVector(command, about, body string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<!-- %s
     %s -->
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:aapt="http://schemas.android.com/aapt"
    android:width="%sdp"
    android:height="%[3]sdp"
    android:viewportWidth="%[3]s"
    android:viewportHeight="%[3]s">
%[4]s</vector>
`, about, written(command), num(Canvas), body)
}

// A stop is a color, written by argb, at a place along a gradient.
type stop struct {
	at    float64
	color string
}

func solid(t tones) []stop { return []stop{{0, argb(t.from, 1)}, {1, argb(t.to, 1)}} }

// gradientPath is a path filled with a gradient. The attributes give the
// gradient's type and place.
func gradientPath(data, attributes string, stops []stop) string {
	var b strings.Builder
	fmt.Fprintf(&b, `    <path android:pathData="%s">
        <aapt:attr name="android:fillColor">
            <gradient %s>
`, data, attributes)
	for _, s := range stops {
		fmt.Fprintf(&b, "                <item android:offset=\"%.3f\" android:color=\"%s\" />\n", s.at, s.color)
	}
	b.WriteString("            </gradient>\n        </aapt:attr>\n    </path>\n")
	return b.String()
}

func linear(x0, y0, x1, y1 float64) string {
	return path(`android:type="linear" android:startX="%s" android:startY="%s" android:endX="%s" android:endY="%s"`, x0, y0, x1, y1)
}

func radial(x, y, r float64) string {
	return path(`android:type="radial" android:centerX="%s" android:centerY="%s" android:gradientRadius="%s"`, x, y, r)
}

// AndroidBackground is the launcher icon's background: the ground and the rings.
// Each Android function takes the command that writes the file, for its comment.
// A vector drawable has no blur, so each ring's shadow is a radial gradient.
func AndroidBackground(p Palette, command string) string {
	body := gradientPath(path("M0,0h%sv%sh%sz", Canvas, Canvas, -Canvas), linear(0, 0, Canvas, Canvas), solid(p.ground))
	for _, ring := range []struct {
		r float64
		t tones
	}{{outerR, p.outer}, {innerR, p.inner}} {
		edge := ring.r + 3*ringDrop.blur
		var stops []stop
		const steps = 6
		// The ring covers the shadow up to dy inside its edge.
		for i := range steps + 1 {
			d := -ringDrop.dy + (3*ringDrop.blur+ringDrop.dy)*float64(i)/steps
			opacity := ringDrop.at(d)
			if i == steps {
				opacity = 0
			}
			stops = append(stops, stop{(ring.r + d) / edge, argb(shadow, opacity)})
		}
		y := headY + ringDrop.dy
		body += gradientPath(circlePath(headX, y, edge), radial(headX, y, edge), stops)
		half := ring.r
		body += gradientPath(circlePath(headX, headY, ring.r), linear(headX-half, headY-half, headX+half, headY+half), solid(ring.t))
	}
	return androidVector(command, "The launcher icon's background: sound waves as rings.", body)
}

// tilted puts paths in the microphone's coordinates onto the canvas.
func tilted(dy float64, body string) string {
	return fmt.Sprintf(`    <group android:translateX="%s" android:translateY="%s" android:rotation="%s">
%s    </group>
`, num(headX), num(headY+dy), num(tilt), body)
}

func flatPath(data, color string) string {
	return fmt.Sprintf("    <path android:fillColor=%q android:pathData=%q />\n", color, data)
}

func linePath(data, color string, width float64) string {
	return fmt.Sprintf("    <path android:strokeColor=%q android:strokeWidth=%q android:strokeLineCap=\"round\" android:pathData=%q />\n",
		color, num(width), data)
}

// AndroidForeground is the launcher icon's foreground: the microphone. Its
// shadow is a few faint outlines, each a little wider than the last.
func AndroidForeground(p Palette, command string) string {
	const steps = 5
	var shade string
	for i := range steps {
		width := 2 * 2 * micDrop.blur * float64(i+1) / steps
		for _, line := range []string{circlePath(0, 0, headR), handlePath(handleCut)} {
			shade += fmt.Sprintf("    <path android:strokeColor=%q android:strokeWidth=%q android:strokeLineJoin=\"round\" android:pathData=%q />\n",
				argb(shadow, micDrop.opacity/2/steps), num(width), line)
		}
	}
	body := tilted(micDrop.dy, shade)
	body += tilted(0, gradientPath(circlePath(0, 0, headR), radial(lightX, lightY, lightR),
		[]stop{{0, argb(white, 1)}, {headMidAt, argb(headMid, 1)}, {1, argb(p.pale, 1)}})+
		linePath(grillePath(), argb(p.collar, grilleOpacity), grilleWidth)+
		gradientPath(handlePath(handleCut), linear(-handleTopR, 0, handleTopR, 0), solid(tones{white, p.pale}))+
		flatPath(buttonPath(), argb(p.button, 1))+
		flatPath(collarPath(), argb(p.collar, 1)))
	return androidVector(command, "The launcher icon's foreground: a stage microphone.", body)
}

// The one-color icon has gaps in place of the color's edges, and waves as lines
// on both sides of the head in place of the rings.
const (
	monoGap       = 1.5
	monoWaveR     = 21.5
	monoWaveWidth = 2.8
	monoWaveSpan  = 32 * math.Pi / 180 // half-angle of each wave
)

// AndroidMonochrome is the one-color icon that Android 13 and later tint for
// themed icons.
func AndroidMonochrome(command string) string {
	ink := argb(white, 1)
	cut := collarY - collarHalfH - monoGap
	half := math.Sqrt(headR*headR - cut*cut)
	x, y := monoWaveR*math.Cos(monoWaveSpan), monoWaveR*math.Sin(monoWaveSpan)
	waves := path("M%s,%s A%s,%s 0 0 1 %s,%s M%s,%s A%s,%s 0 0 0 %s,%s",
		x, -y, monoWaveR, monoWaveR, x, y, -x, -y, monoWaveR, monoWaveR, -x, y)
	handle := handlePath(collarY+collarHalfH+monoGap) + " " + buttonPath()
	body := tilted(0, flatPath(path("M%s,%s A%s,%s 0 1 1 %s,%s Z", -half, cut, headR, headR, half, cut), ink)+
		flatPath(collarPath(), ink)+
		fmt.Sprintf("    <path android:fillColor=%q android:fillType=\"evenOdd\" android:pathData=%q />\n", ink, handle)+
		linePath(waves, ink, monoWaveWidth))
	return androidVector(command, "The launcher icon in one color, for themed icons.", body)
}
