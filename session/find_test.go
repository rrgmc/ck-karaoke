package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rrgmc/ck-karaoke/client"
)

func TestTheStartAddress(t *testing.T) {
	dir := t.TempDir()
	lastAddrFile := filepath.Join(dir, "device.addr")
	require.NoError(t, os.WriteFile(lastAddrFile, []byte("192.0.2.9:35379\n"), 0o644))

	assert.Equal(t, "192.0.2.5:35379", StartAddr("192.0.2.5", lastAddrFile))
	assert.Equal(t, "192.0.2.9:35379", StartAddr("", lastAddrFile))
	assert.Empty(t, StartAddr("", filepath.Join(dir, "none.addr")))
}

func TestDeviceResolverKeepsTheCurrentAddress(t *testing.T) {
	lastAddrFile := filepath.Join(t.TempDir(), "device.addr")
	found := []client.Device{{Addr: "192.0.2.5:35379"}, {Addr: "192.0.2.9:35379"}}
	resolve := func(context.Context) (string, []client.Device, error) {
		return found[0].Addr, found, nil
	}
	fn := DeviceResolver(resolve, lastAddrFile, quietLogger())

	addr, err := fn(context.Background(), "192.0.2.9:35379")
	require.NoError(t, err)
	assert.Equal(t, "192.0.2.9:35379", addr)

	addr, err = fn(context.Background(), "192.0.2.7:35379")
	require.NoError(t, err)
	assert.Equal(t, "192.0.2.5:35379", addr)
	assert.Equal(t, "192.0.2.5:35379", ReadAddr(lastAddrFile))
}
