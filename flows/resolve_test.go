package flows

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/protocol"
)

// With searchFirst, Run searches before it dials. The search here lasts until
// the test cancels it, so no dial ever starts.
func TestDeviceSearchesBeforeTheFirstDial(t *testing.T) {
	d := testDevice(t)
	called := make(chan string, 1)
	d.SetResolver(func(ctx context.Context, current string) (string, error) {
		called <- current
		<-ctx.Done()
		return "", ctx.Err()
	}, true)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.Run(ctx)
	}()

	select {
	case current := <-called:
		assert.Equal(t, "127.0.0.1:1", current)
	case <-time.After(5 * time.Second):
		t.Fatal("the device was not searched for")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
}

func TestResearchMovesToTheFoundAddress(t *testing.T) {
	d := testDevice(t)
	d.SetResolver(func(context.Context, string) (string, error) {
		return "127.0.0.1:2", nil
	}, false)

	d.research(context.Background())
	assert.Equal(t, "127.0.0.1:2", d.Addr())
}

func TestResearchKeepsTheAddressWhenNothingAnswers(t *testing.T) {
	d := testDevice(t)
	d.SetResolver(func(context.Context, string) (string, error) {
		return "", errors.New("no device")
	}, false)

	d.research(context.Background())
	assert.Equal(t, "127.0.0.1:1", d.Addr())
}

// With no address, Run keeps searching on a short pause and never dials.
func TestDeviceWithoutAnAddressKeepsSearching(t *testing.T) {
	saved := noAddressPause
	noAddressPause = time.Millisecond
	t.Cleanup(func() { noAddressPause = saved })

	d := testDevice(t)
	d.mu.Lock()
	d.addr = ""
	d.mu.Unlock()
	calls := make(chan struct{}, 10)
	d.SetResolver(func(context.Context, string) (string, error) {
		select {
		case calls <- struct{}{}:
		default:
		}
		return "", errors.New("no device")
	}, true)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.Run(ctx)
	}()
	for range 3 {
		select {
		case <-calls:
		case <-time.After(5 * time.Second):
			t.Fatal("the search did not repeat")
		}
	}
	assert.ErrorIs(t, d.LastError(), ErrNoDevice)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return")
	}
}

// Before Run, a device with no address is still being looked for, and one with
// an address is offline.
func TestDeviceStartingErrorDependsOnTheAddress(t *testing.T) {
	for _, tt := range []struct {
		name, addr string
		want       error
	}{
		{"no address", "", ErrNoDevice},
		{"an address", "127.0.0.1:1", ErrOffline},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDevice(tt.addr, protocol.Identity{}, slog.New(slog.DiscardHandler), nil)
			assert.False(t, d.Online())
			assert.ErrorIs(t, d.LastError(), tt.want)
		})
	}
}

// runDevice runs a device against a port where nothing answers, until the test
// ends. The returned counter counts searches.
func runDevice(t *testing.T) (*Device, *atomic.Int32) {
	t.Helper()
	d := testDevice(t)
	var searches atomic.Int32
	d.SetResolver(func(_ context.Context, current string) (string, error) {
		searches.Add(1)
		return current, nil
	}, true)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); d.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return d, &searches
}

// Suspend during a dial ends the dial, so an app that is about to be frozen
// need not wait for it.
func TestSuspendCutsADialShort(t *testing.T) {
	d, searches := runDevice(t)
	require.Eventually(t, func() bool { return searches.Load() > 0 }, 5*time.Second, time.Millisecond)
	assert.NoError(t, d.WaitSuspended(t.Context()), "nothing to wait for")

	d.Suspend()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, d.WaitSuspended(ctx))
	before := searches.Load()
	d.Search()
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, before, searches.Load(), "a suspended device does not search")

	d.Resume()
	require.Eventually(t, func() bool { return searches.Load() > before }, 5*time.Second, time.Millisecond)
}

func TestSearchLooksAgainAtOnce(t *testing.T) {
	d, searches := runDevice(t)
	require.Eventually(t, func() bool { return searches.Load() > 0 }, 5*time.Second, time.Millisecond)
	for range 3 {
		before := searches.Load()
		d.Search()
		require.Eventually(t, func() bool { return searches.Load() > before }, 2*time.Second, time.Millisecond)
	}
}
