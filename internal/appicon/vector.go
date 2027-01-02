package appicon

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

// genicon is the command that writes Files.
const genicon = "internal/cmd/genicon"

// written is the comment in every vector file. It names the command that writes
// the file.
func written(command string) string {
	return "Written by " + command + " from internal/appicon; do not edit."
}

// num writes a coordinate with at most two decimals.
func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100+0, 'f', -1, 64)
}

// path fills in a path's coordinates, one for each %s.
func path(format string, values ...float64) string {
	args := make([]any, len(values))
	for i, v := range values {
		args[i] = num(v)
	}
	return fmt.Sprintf(format, args...)
}

func circlePath(x, y, r float64) string {
	return path("M%s,%s a%s,%s 0 1 1 %s,0 a%s,%s 0 1 1 %s,0 Z", x-r, y, r, r, 2*r, r, r, -2*r)
}

// handlePath is the handle from the height cut down.
func handlePath(cut float64) string {
	sin, cos := handleSlope()
	// The sides run between the points where they touch the two circles.
	topX, topY := handleTopR*cos, handleTopY+handleTopR*sin
	endX, endY := handleEndR*cos, handleEndY+handleEndR*sin
	cutX := topX + (endX-topX)*(cut-topY)/(endY-topY)
	return path("M%s,%s H%s L%s,%s A%s,%s 0 0 1 %s,%s Z",
		-cutX, cut, cutX, endX, endY, handleEndR, handleEndR, -endX, endY)
}

// barPath is a segment with round ends, along one axis.
func barPath(halfW, top, bottom, r float64) string {
	return path("M%s,%s H%s A%s,%s 0 0 1 %s,%s V%s A%s,%s 0 0 1 %s,%s H%s A%s,%s 0 0 1 %s,%s V%s A%s,%s 0 0 1 %s,%s Z",
		-halfW+r, top, halfW-r, r, r, halfW, top+r, bottom-r, r, r, halfW-r, bottom,
		-halfW+r, r, r, -halfW, bottom-r, top+r, r, r, -halfW+r, top)
}

func collarPath() string {
	return barPath(collarHalfW, collarY-collarHalfH, collarY+collarHalfH, collarHalfH)
}

func buttonPath() string {
	return barPath(buttonR, buttonTop-buttonR, buttonBottom+buttonR, buttonR)
}

// grillePath is the grille's lines, each cut off at the head's edge.
func grillePath() string {
	var lines []string
	for i := math.Ceil(-headR * math.Sqrt2 / grilleStep); i*grilleStep < headR*math.Sqrt2; i++ {
		// The line u - v = k, and its mirror image.
		k := i * grilleStep
		half := math.Sqrt(headR*headR-k*k/2) / math.Sqrt2
		lines = append(lines,
			path("M%s,%s L%s,%s", k/2-half, -k/2-half, k/2+half, -k/2+half),
			path("M%s,%s L%s,%s", k/2-half, k/2+half, k/2+half, k/2-half))
	}
	return strings.Join(lines, " ")
}

func hex(c color.NRGBA) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// SVG is the icon as the other platforms crop it, for the web site.
func SVG(p Palette) string {
	var b strings.Builder
	linear := func(id string, t tones, more string) {
		fmt.Fprintf(&b, "    <linearGradient id=%q %s><stop offset=\"0\" stop-color=%q/><stop offset=\"1\" stop-color=%q/></linearGradient>\n",
			id, more, hex(t.from), hex(t.to))
	}
	blur := func(id string, d drop) {
		fmt.Fprintf(&b, "    <filter id=%q x=\"-30%%\" y=\"-30%%\" width=\"160%%\" height=\"160%%\" color-interpolation-filters=\"sRGB\"><feDropShadow dx=\"0\" dy=\"%s\" stdDeviation=\"%s\" flood-color=%q flood-opacity=\"%s\"/></filter>\n",
			id, num(d.dy), num(d.blur), hex(shadow), num(d.opacity))
	}
	const crop = 1.2 // the scale of the other platforms' rasters
	side := Canvas / crop
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8"?>
<!-- %s -->
<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s %[2]s %s %[3]s" width="1024" height="1024">
  <defs>
`, written(genicon), num((Canvas-side)/2), num(side))
	const diagonal = `x1="0" y1="0" x2="1" y2="1"`
	linear("ground", p.ground, diagonal)
	linear("outer", p.outer, diagonal)
	linear("inner", p.inner, diagonal)
	linear("handle", tones{white, p.pale}, fmt.Sprintf(`gradientUnits="userSpaceOnUse" x1="%s" x2="%s"`, num(-handleTopR), num(handleTopR)))
	fmt.Fprintf(&b, "    <radialGradient id=\"head\" gradientUnits=\"userSpaceOnUse\" cx=\"%s\" cy=\"%s\" r=\"%s\"><stop offset=\"0\" stop-color=%q/><stop offset=\"%s\" stop-color=%q/><stop offset=\"1\" stop-color=%q/></radialGradient>\n",
		num(lightX), num(lightY), num(lightR), hex(white), num(headMidAt), hex(headMid), hex(p.pale))
	blur("ring-shadow", ringDrop)
	blur("mic-shadow", micDrop)
	fmt.Fprintf(&b, `  </defs>
  <rect width="%s" height="%[1]s" fill="url(#ground)"/>
  <!-- The sound waves -->
  <circle cx="%[2]s" cy="%[3]s" r="%[4]s" fill="url(#outer)" filter="url(#ring-shadow)"/>
  <circle cx="%[2]s" cy="%[3]s" r="%[5]s" fill="url(#inner)" filter="url(#ring-shadow)"/>
  <!-- The microphone -->
  <g filter="url(#mic-shadow)">
    <g transform="translate(%[2]s %[3]s) rotate(%[6]s)">
      <circle r="%[7]s" fill="url(#head)"/>
      <path d="%[8]s" fill="none" stroke="%[9]s" stroke-opacity="%[10]s" stroke-width="%[11]s"/>
      <path d="%[12]s" fill="url(#handle)"/>
      <path d="%[13]s" fill="%[14]s"/>
      <path d="%[15]s" fill="%[9]s"/>
    </g>
  </g>
</svg>
`, num(Canvas), num(headX), num(headY), num(outerR), num(innerR), num(tilt), num(headR),
		grillePath(), hex(p.collar), num(grilleOpacity), num(grilleWidth),
		handlePath(handleCut), buttonPath(), hex(p.button), collarPath())
	return b.String()
}
