package fakeunit_test

import (
	"context"
	"testing"
	"time"

	"github.com/sandertv/go-raknet"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/internal/fakeunit"
)

// A unit may go away at any moment of a client's greeting. The race detector
// says whether it does so cleanly.
func TestStoppingWhileAClientConnects(t *testing.T) {
	for round := range 30 {
		u, err := fakeunit.Listen("127.0.0.1:0")
		require.NoError(t, err)
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		done := make(chan struct{})
		go func() {
			defer close(done)
			c, err := raknet.Dialer{ProtocolVersion: client.ProtocolVersion}.DialContext(ctx, u.Addr)
			if err == nil {
				_ = c.Close()
			}
		}()
		time.Sleep(time.Duration(round) * 100 * time.Microsecond)
		u.Stop()
		cancel()
		<-done
	}
}
