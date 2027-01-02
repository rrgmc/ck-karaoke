package appicon

import (
	"encoding/xml"
	"io"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The vector files in the repository come from this package: after a change,
// run go run ./internal/cmd/genicon.
func TestFilesAreCurrent(t *testing.T) {
	for path, want := range Files() {
		got, err := os.ReadFile("../../" + path)
		require.NoError(t, err)
		// Git may check text out with Windows line ends.
		assert.Equal(t, want, strings.ReplaceAll(string(got), "\r\n", "\n"), path)

		d := xml.NewDecoder(strings.NewReader(want))
		for err == nil {
			_, err = d.Token()
		}
		assert.ErrorIs(t, err, io.EOF, path)
	}
}

// Every Android launcher keeps at least a circle of 66 units.
func TestTheMicrophoneStaysInTheSafeZone(t *testing.T) {
	for y := 0.0; y <= Canvas; y += 0.25 {
		for x := 0.0; x <= Canvas; x += 0.25 {
			if micDistance(untilt(x-headX, y-headY)) <= 0 {
				assert.LessOrEqual(t, math.Hypot(x-center, y-center), 33.0, "at %v,%v", x, y)
			}
		}
	}
}

func TestDraw(t *testing.T) {
	for _, size := range []int{16, 128} {
		img := Draw(size, size, 1.2, Queue)
		assert.True(t, img.Opaque())
		at := func(x, y float64) [3]uint8 {
			toPixel := func(v float64) int { return int((center + (v-center)*1.2) / Canvas * float64(size)) }
			c := img.NRGBAAt(toPixel(x), toPixel(y))
			return [3]uint8{c.R, c.G, c.B}
		}
		head, inner, ground := at(headX, headY-3), at(headX, headY-innerR+5), at(12, 96)
		assert.Greater(t, head[2], uint8(200), "the head is white")
		assert.Less(t, inner[2], uint8(100), "the inner ring is amber")
		assert.Greater(t, inner[0], uint8(200), "the inner ring is amber")
		assert.Less(t, ground[0], uint8(170), "the ground is dark rose")
	}
}

func TestDrawMacHasAMarginAndRoundCorners(t *testing.T) {
	const size = 128
	img := DrawMac(size, 1.2, Unit)
	// The plate starts 100/1024 from the edge.
	assert.Zero(t, img.NRGBAAt(11, size/2).A, "the margin")
	assert.Zero(t, img.NRGBAAt(15, 15).A, "the corner")
	assert.EqualValues(t, 255, img.NRGBAAt(14, size/2).A, "the plate")
	side := 2 * plateHalf * size
	x, y := size/2+(headX-center)*1.2/Canvas*side, size/2+(headY-center)*1.2/Canvas*side
	assert.Greater(t, img.NRGBAAt(int(x), int(y)).R, uint8(190), "the microphone")
}
