package demo

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/webui"
)

func id(n int) string { return strconv.Itoa(firstID + n) }

func queued(m *Machine) []string {
	var out []string
	for _, e := range m.Queue().Entries {
		out = append(out, e.SongID)
	}
	return out
}

func TestTheDemoStartsWithSomethingToSee(t *testing.T) {
	m := New("Me")
	assert.Equal(t, id(0), m.Status().SongID)
	assert.Len(t, m.Status().Lyrics, 2)
	assert.NotEmpty(t, m.Status().Next)
	assert.Equal(t, []string{id(9), id(24)}, queued(m))
	assert.True(t, m.Capabilities().Demo)
}

func TestSongActionsChangeTheQueue(t *testing.T) {
	m, ctx := New("Me"), t.Context()
	require.NoError(t, m.SongAction(ctx, "reserve", id(1)))
	require.NoError(t, m.SongAction(ctx, "reserve", id(1)))
	assert.Equal(t, []string{id(9), id(24), id(1)}, queued(m), "a song is queued once")
	assert.Equal(t, "Me", m.Queue().Entries[2].By)

	require.NoError(t, m.SongAction(ctx, "reserve-top", id(24)))
	assert.Equal(t, []string{id(24), id(9), id(1)}, queued(m))

	require.NoError(t, m.EntryAction(ctx, "up", id(1)))
	require.NoError(t, m.EntryAction(ctx, "up", id(24)))
	assert.Equal(t, []string{id(24), id(1), id(9)}, queued(m), "the first one cannot move up")

	require.NoError(t, m.SongAction(ctx, "play", id(1)))
	assert.Equal(t, id(1), m.Status().SongID)
	require.NoError(t, m.EntryAction(ctx, "remove", id(9)))
	require.NoError(t, m.EntryAction(ctx, "remove", id(9)))
	assert.Equal(t, []string{id(24)}, queued(m))

	assert.Error(t, m.SongAction(ctx, "reserve", "1"))
	assert.Error(t, m.SongAction(ctx, "explode", id(1)))
	assert.Error(t, m.EntryAction(ctx, "explode", id(1)))
}

func TestPlaybackMovesOn(t *testing.T) {
	m, ctx := New("Me"), t.Context()
	var states []*webui.Status
	var queues []*webui.Queue
	m.OnStatus(func(st *webui.Status) { states = append(states, st) })
	m.OnQueue(func(q *webui.Queue) { queues = append(queues, q) })

	m.advance(tick)
	require.Len(t, states, 1)
	assert.Equal(t, tick, states[0].Position)
	assert.Empty(t, queues, "the queue did not change")

	require.NoError(t, m.Control(ctx, "pause", 0, 0))
	m.advance(songLength)
	assert.Equal(t, tick, m.Status().Position, "a paused song stands still")

	require.NoError(t, m.Control(ctx, "pause", 0, 0))
	m.advance(songLength)
	assert.Equal(t, id(9), m.Status().SongID)
	assert.Len(t, queues, 1)

	require.NoError(t, m.Control(ctx, "skip", 0, 0))
	require.NoError(t, m.Control(ctx, "skip", 0, 0))
	assert.Empty(t, m.Status().Title, "nothing is left to play")
	require.NoError(t, m.SongAction(ctx, "reserve", id(3)))
	assert.Equal(t, id(3), m.Status().SongID, "a song added to an idle machine starts")
}

func TestTheMixerStaysInRange(t *testing.T) {
	m, ctx := New("Me"), t.Context()
	for range 20 {
		require.NoError(t, m.Control(ctx, "key", 1, 0))
		require.NoError(t, m.Control(ctx, "tempo", -1, 0))
	}
	assert.Equal(t, maxShift, m.Status().Key)
	assert.Equal(t, -maxShift, m.Status().Tempo)
	require.NoError(t, m.Control(ctx, "reset-key", 0, 0))
	assert.Zero(t, m.Status().Key)

	before := m.Status().Volume
	require.NoError(t, m.Control(ctx, "volume", before+100000, 0))
	assert.Greater(t, m.Status().Volume, before)
	assert.LessOrEqual(t, m.Status().Volume, 100)
	assert.Error(t, m.Control(ctx, "explode", 0, 0))
}
