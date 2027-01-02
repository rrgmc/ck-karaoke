package appicon

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The icon's source and the drawables of the web-based Android app are written
// by hand, and hold the same shapes.
func TestPathsMatchTheSources(t *testing.T) {
	head, mic, waves := Paths()
	svg, err := os.ReadFile("../../assets/icon/icon.svg")
	require.NoError(t, err)
	// The SVG has one element for each line.
	for _, paths := range []string{head, mic, waves} {
		for line := range strings.SplitSeq(paths, " M") {
			assert.Contains(t, string(svg), `"M`+strings.TrimPrefix(line, "M")+`"`)
		}
	}
	xml, err := os.ReadFile("../../ports/android/app/src/main/res/drawable/ic_launcher_foreground.xml")
	require.NoError(t, err)
	for _, paths := range []string{head, mic, waves} {
		assert.Contains(t, string(xml), `android:pathData="`+paths+`"`)
	}
}

func TestDrawMacHasAMarginAndRoundCorners(t *testing.T) {
	const size = 128
	img := DrawMac(size, 1.2, Unit)
	// The plate starts 100/1024 from the edge.
	assert.Zero(t, img.NRGBAAt(11, size/2).A, "the margin")
	assert.Zero(t, img.NRGBAAt(15, 15).A, "the corner")
	assert.EqualValues(t, 255, img.NRGBAAt(14, size/2).A, "the plate")
	assert.EqualValues(t, 255, img.NRGBAAt(size/2, size/2).R, "the microphone")
}

func TestDrawIsOpaque(t *testing.T) {
	assert.True(t, Draw(64, 64, 1.2, Queue).Opaque())
}
