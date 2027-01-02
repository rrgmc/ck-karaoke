package main

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheAPIIsReadFromTheSource(t *testing.T) {
	a, err := readAPI(root)
	require.NoError(t, err)
	find := func(name string) *apiType {
		i := slices.IndexFunc(a.types, func(t *apiType) bool { return t.name == name })
		require.GreaterOrEqual(t, i, 0, name)
		return a.types[i]
	}

	assert.Equal(t, failure, find("SessionError").kind)
	assert.Equal(t, enum, find("Code").kind)
	for _, f := range find("SessionOptions").fields {
		assert.NotContains(t, []string{"Logger", "Resolve", "Fetch"}, f.goName, "these stay in Go")
	}
	assert.Equal(t, union, find("Update").kind)
	assert.True(t, find("BrowseRequest").sent)
	assert.False(t, find("Song").sent)

	// Browse embeds its request, whose fields are then its own.
	fields := map[string]refKind{}
	for _, f := range find("Browse").fields {
		fields[f.json] = f.typ.kind
	}
	assert.Equal(t, refString, fields["text"])
	assert.Equal(t, refList, fields["songs"])

	steps := map[string]apiStep{}
	for _, s := range a.steps {
		steps[s.name()] = s
	}
	assert.NotContains(t, steps, "close")
	assert.True(t, steps["suspend"].atOnce())
	assert.False(t, steps["browse"].atOnce())
	assert.True(t, steps["wordsFor"].free)
	assert.NotEmpty(t, steps["browse"].doc)
}

func TestNames(t *testing.T) {
	assert.Equal(t, "songID", camel("song_id", "ID"))
	assert.Equal(t, "songId", camel("songID", "Id"))
	assert.Equal(t, "notASongList", camel("not-a-song-list", "ID"))
	assert.Equal(t, "RESERVE_TOP", kotlinEntry("reserve-top"))
	assert.Equal(t, "`repeat`", swiftQuoted("repeat"))
}

func TestComments(t *testing.T) {
	names := map[string]string{"SongID": "songID", "Queue": "queue"}
	assert.Equal(t, []string{"`songID` is on the Queue tab, see", "flows.Queue.", "", "`queue` has it."},
		comment("SongID is on the\nQueue tab, see flows.Queue.\n\nQueue has it.\n", 34, names))
}
