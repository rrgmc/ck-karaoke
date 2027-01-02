package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The least contrast that WCAG AA asks for.
const (
	words = 4.5 // text
	marks = 3.0 // large text, and a control or a mark
)

// pairs says which color stands on which. A new use of a color in an app is a
// new name here.
var pairs = []struct {
	front   string
	least   float64
	grounds string
}{
	{"text", words, "screen surface surfacePressed raised nowSoft alertSoft goodSoft actionSoft"},
	{"textDim", words, "screen surface surfacePressed raised nowSoft"},
	{"action", marks, "screen surface raised divider actionSoft nowSoft"},
	{"onAction", words, "action actionPressed"},
	{"actionText", words, "screen surface raised actionSoft actionSoftPressed"},
	{"now", words, "screen surface raised nowSoft nowSoftPressed"},
	{"nowMark", marks, "screen surface raised divider nowSoft nowSoftPressed"},
	{"onNowFill", words, "nowFill"},
	{"alert", words, "screen surface raised alertSoft alertSoftPressed"},
	{"onAlert", words, "alert"},
	{"good", words, "screen surface raised goodSoft"},
}

// luminance is WCAG's relative luminance, from 0 for black to 1 for white.
func luminance(value rgb) float64 {
	part := func(shift int) float64 {
		v := float64(value>>shift&0xFF) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*part(16) + 0.7152*part(8) + 0.0722*part(0)
}

func contrast(one, other rgb) float64 {
	a, b := luminance(one), luminance(other)
	return (max(a, b) + 0.05) / (min(a, b) + 0.05)
}

func TestContrastIsThePublishedMeasure(t *testing.T) {
	assert.InDelta(t, 21, contrast(0x000000, 0xFFFFFF), 0.001)
	assert.InDelta(t, 4.478, contrast(0x777777, 0xFFFFFF), 0.001)
}

func TestEveryPairCanBeRead(t *testing.T) {
	for _, app := range apps {
		named := map[string]namedColor{}
		used := map[string]bool{}
		for _, color := range app.colors() {
			assert.NotContains(t, named, color.name, "a name is there once")
			named[color.name] = color
		}
		for _, pair := range pairs {
			require.Contains(t, named, pair.front)
			used[pair.front] = true
			for _, name := range strings.Fields(pair.grounds) {
				require.Contains(t, named, name)
				used[name] = true
				front, ground := named[pair.front], named[name]
				what := fmt.Sprintf("%s: %s on %s", app.folder, pair.front, name)
				assert.GreaterOrEqual(t, contrast(front.light, ground.light), pair.least, "light, "+what)
				assert.GreaterOrEqual(t, contrast(front.dark, ground.dark), pair.least, "dark, "+what)
			}
		}
		for name := range named {
			assert.True(t, used[name], "%s is in no pair, so nobody checked its contrast", name)
		}
	}
}

// Where each light value is in app.css: a rule and a property. A color that is
// not here has a value of its own, and its comment in colors.go says why.
var (
	sharedCSS = map[string][2]string{
		"screen":           {":root", "--page-bg"},
		"surface":          {":root", "--surface-bg"},
		"raised":           {":root", "--page-bg"},
		"divider":          {":root", "--line"},
		"text":             {":root", "--ink"},
		"textDim":          {":root", "--muted"},
		"nowSoft":          {":root", "--fav-bg"},
		"nowSoftPressed":   {".star-btn.btn-warning", "--bs-btn-hover-bg"},
		"nowFill":          {":root", "--fav"},
		"onNowFill":        {".browse-favorites .browse-bar .btn-primary", "--bs-btn-color"},
		"alert":            {":root", "--danger-ink"},
		"alertSoft":        {":root", "--danger-soft"},
		"alertSoftPressed": {":root", "--danger-soft-press"},
	}
	accentCSS = map[string]string{
		"action":            "--accent",
		"actionPressed":     "--accent-press",
		"actionSoft":        "--accent-soft",
		"actionSoftPressed": "--accent-soft-press",
		"actionText":        "--accent-ink",
	}
)

func TestTheLightSetIsTheStylesheets(t *testing.T) {
	source, err := os.ReadFile("../../../webui/static/app.css")
	require.NoError(t, err)
	css := string(source)

	compare := func(colors []namedColor, name, rule, property string) {
		_, after, ok := strings.Cut(css, "\n"+rule+" {")
		require.True(t, ok, "no rule %s", rule)
		body, _, _ := strings.Cut(after, "\n}")
		_, after, ok = strings.Cut(body, "\n  "+property+": #")
		require.True(t, ok, "no %s in %s", property, rule)
		digits, _, _ := strings.Cut(after, ";")
		if len(digits) == 3 {
			digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
		}
		value, err := strconv.ParseUint(digits, 16, 24)
		require.NoError(t, err)
		for _, color := range colors {
			if color.name == name {
				assert.Equal(t, rgb(value), color.light, "%s is not %s of %s", name, property, rule)
				return
			}
		}
		t.Errorf("no color is called %s", name)
	}
	for name, place := range sharedCSS {
		compare(sharedColors, name, place[0], place[1])
	}
	for name, property := range accentCSS {
		compare(teal, name, ":root", property)
		compare(amber, name, `:root[data-accent="amber"]`, property)
	}
}
