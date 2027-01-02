package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const root = "../../.."

func TestEveryIconOfThePageIsRead(t *testing.T) {
	source, err := os.ReadFile(root + "/" + iconsTemplate)
	require.NoError(t, err)
	icons, err := readIcons(root)
	require.NoError(t, err)
	assert.Len(t, icons, strings.Count(string(source), "if eq .")+1, "and the folder")

	files := fileSet{}
	addIcons(files, icons)
	assert.Contains(t, files, android+"/main/res/drawable/ic_star_on.xml")
	assert.Contains(t, files, apple+"/Shared/Assets.xcassets/star-on.imageset/star-on.svg")
}

// The icons are drawn with the stroke that the web page gives them.
func TestTheStrokeIsTheStylesheets(t *testing.T) {
	css, err := os.ReadFile(root + "/webui/static/app.css")
	require.NoError(t, err)
	_, after, ok := strings.Cut(string(css), "\n.icon {")
	require.True(t, ok)
	rule, _, _ := strings.Cut(after, "}")
	for _, line := range []string{
		"fill: none;", "stroke: currentColor;", "stroke-width: " + iconStroke + ";",
		"stroke-linecap: round;", "stroke-linejoin: round;",
	} {
		assert.Contains(t, rule, line)
	}
}

func TestShapes(t *testing.T) {
	shapes, err := parseShapes(`<g class="icon-fill"><circle cx="5" cy="12" r="2.5"/></g>`+
		`<rect x="2" y="4" width="19" height="12" rx="2.5"/><path d="M1 1h2"/>`, true)
	require.NoError(t, err)
	assert.Equal(t, []shape{
		{"M2.5 12a2.5 2.5 0 1 0 5 0a2.5 2.5 0 1 0 -5 0z", true, true},
		{"M4.5 4h14a2.5 2.5 0 0 1 2.5 2.5v7a2.5 2.5 0 0 1 -2.5 2.5h-14a2.5 2.5 0 0 1 -2.5 -2.5v-7a2.5 2.5 0 0 1 2.5 -2.5z", false, true},
		{"M1 1h2", false, true},
	}, shapes)
}

func TestWhatIsNotKnownIsRefused(t *testing.T) {
	for _, body := range []string{
		``,
		`words`,
		`<ellipse rx="1"/>`,
		`<circle cx="1" cy="1"/>`,
		`<g transform="scale(2)"><path d="M1 1h1"/></g>`,
		`<path stroke-width="3" d="M1 1h1"/>`,
		`<path class="other" d="M1 1h1"/>`,
		`<path/>`,
		`<path d="h1"/>`,
		`<path d="M1 1h"/>`,
		`<path d="M1 1x2"/>`,
		// Android reads the flags "01" as one number.
		`<path d="M1 1a2 2 0 013 3"/>`,
	} {
		_, err := parseShapes(body, true)
		assert.Error(t, err, body)
	}
	_, err := parseShapes(`<path d="M1 1h1"/>`, false)
	assert.Error(t, err, "nothing paints it")
}
