package client_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/internal/fakeunit"
)

var quiet = client.Options{Logger: slog.New(slog.DiscardHandler)}

func TestASessionOpensAndCloses(t *testing.T) {
	unit := fakeunit.Start(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	c, err := client.Dial(ctx, unit.Addr, quiet)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return c.Status() != nil }, 5*time.Second, time.Millisecond)
	assert.Equal(t, fakeunit.Song, c.Status().CurrentSong)

	// The session outlives the context of its dial.
	cancel()
	before := c.Status()
	require.Eventually(t, func() bool { return c.Status() != before }, 5*time.Second, time.Millisecond)

	require.NoError(t, c.Close())
	require.Eventually(t, func() bool { return unit.Sessions() == 0 }, 2*time.Second, time.Millisecond,
		"the unit was told")
}

// A dial to a place where nothing answers ends with its context, and not with
// its deadline.
func TestACanceledDialEndsAtOnce(t *testing.T) {
	silent, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer silent.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	time.AfterFunc(100*time.Millisecond, cancel)
	begin := time.Now()
	_, err = client.Dial(ctx, silent.LocalAddr().String(), quiet)
	assert.Error(t, err)
	assert.Less(t, time.Since(begin), 5*time.Second)
}
