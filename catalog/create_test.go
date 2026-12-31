package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWritesASongListThatOpensAndSearches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.db")
	require.NoError(t, Create(path, "TEST", []Song{
		{ID: 1, Title: "ÁGUA-DE-COCO", Artist: "Dona Berinjela", Language: "Portuguese", LanType: 2},
		{ID: 2, Title: "7 LEFT SOCKS", Artist: "The Socks", Language: "English", LanType: 1},
		{ID: 3, Title: "ZEBRA'S LUNCH", Artist: "The Socks", Language: "English", LanType: 1},
	}))
	require.NoError(t, Verify(path))

	db, err := Open(path)
	require.NoError(t, err)
	defer db.Close()
	assert.Equal(t, 3, db.Info().Songs)
	assert.Equal(t, 2, db.Info().Singers)
	assert.Equal(t, 1, db.LanTypeNamed(t.Context(), "English"))

	for _, tc := range []struct {
		name  string
		query Query
		want  int
	}{
		{"without the accent", Query{Text: "agua"}, 1},
		{"by its number", Query{Text: "2"}, 2},
		{"by its letter", Query{Alpha: AlphaIndexFor("A")}, 1},
		{"by a digit", Query{Alpha: AlphaIndexFor("0")}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.query.Limit = 10
			songs, total, err := db.Search(t.Context(), tc.query)
			require.NoError(t, err)
			require.Equal(t, 1, total)
			assert.Equal(t, tc.want, songs[0].ID)
		})
	}
	assert.Equal(t, "ZEBRAS LUNCH", firstWord("ZEBRA'S LUNCH"))
}

func TestCreateLeavesAnExistingFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.db")
	require.NoError(t, os.WriteFile(path, []byte("mine"), 0o600))
	require.ErrorIs(t, Create(path, "TEST", nil), os.ErrExist)
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "mine", string(b))
}
