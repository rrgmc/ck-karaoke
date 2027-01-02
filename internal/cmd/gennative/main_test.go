package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/internal/appicon"
)

func TestACheckFindsWhatWritingRepairs(t *testing.T) {
	const (
		plus     = android + "/main/res/drawable/ic_plus.xml"
		oldIcon  = android + "/main/res/drawable/ic_old.xml"
		byHand   = android + "/main/res/drawable/ic_hand.xml"
		oldImage = apple + "/Shared/Assets.xcassets/old.imageset/old.svg"
	)
	icons, err := readIcons(root)
	require.NoError(t, err)
	files := fileSet{}
	addIcons(files, icons)
	addColors(files)

	dir := t.TempDir()
	put := func(name, content string) {
		file := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	assert.Error(t, checkAll(dir, files), "nothing is written yet")
	_, err = writeAll(dir, files)
	require.NoError(t, err)
	require.NoError(t, checkAll(dir, files))

	put(byHand, "<vector/>")
	require.NoError(t, checkAll(dir, files), "a file without the mark is not this command's")

	put(plus, "changed by hand")
	put(oldIcon, "<!-- "+written+" -->")
	put(oldImage, "")
	err = checkAll(dir, files)
	assert.ErrorContains(t, err, plus+" differs")
	assert.ErrorContains(t, err, oldIcon+" is not generated any more")
	assert.ErrorContains(t, err, oldImage+" is not generated any more")

	changed, err := writeAll(dir, files)
	require.NoError(t, err)
	assert.Equal(t, 3, changed)
	require.NoError(t, checkAll(dir, files))
	assert.NoDirExists(t, filepath.Dir(filepath.Join(dir, oldImage)))
	assert.FileExists(t, filepath.Join(dir, byHand))
}

func TestPicturesMayDifferByOneStep(t *testing.T) {
	encode := func(change uint8) []byte {
		img := appicon.Draw(8, 8, 1, appicon.Unit)
		img.Pix[0] += change
		var b bytes.Buffer
		require.NoError(t, png.Encode(&b, img))
		return b.Bytes()
	}
	assert.True(t, same("a.png", encode(0), encode(1)))
	assert.False(t, same("a.png", encode(0), encode(2)))
	assert.False(t, same("a.png", nil, encode(0)))
}
