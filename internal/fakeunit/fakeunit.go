// Package fakeunit is a karaoke unit for tests: it listens on this computer
// only, opens sessions, echoes commands and sends its state.
package fakeunit

import (
	"errors"
	"maps"
	"net"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sandertv/go-raknet"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/protocol"
)

// Song is the song the unit plays.
const Song = "FAKE SONG"

// playback marks a frame with the playback state.
const playback protocol.Command = 0x00

// Unit is a running fake unit.
type Unit struct {
	// Addr is where it listens.
	Addr string

	listener *raknet.Listener
	mu       sync.Mutex
	conns    map[*raknet.Conn]bool
	opened   atomic.Int32
	stopping atomic.Bool
}

// Start runs a unit until the test ends.
func Start(t testing.TB) *Unit {
	t.Helper()
	u, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("starting a fake unit: %v", err)
	}
	t.Cleanup(u.Stop)
	return u
}

// Listen runs a unit at addr until Stop.
func Listen(addr string) (*Unit, error) {
	l, err := raknet.ListenConfig{
		ProtocolVersion: client.ProtocolVersion, UpstreamPacketListener: quietListener{},
	}.Listen(addr)
	if err != nil {
		return nil, err
	}
	u := &Unit{Addr: l.Addr().String(), listener: l, conns: map[*raknet.Conn]bool{}}
	go u.accept()
	return u, nil
}

// Sessions is how many sessions are open. One that was not closed cleanly stays
// open here for several seconds, as on a real unit.
func (u *Unit) Sessions() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.conns)
}

// Opened is how many sessions were ever opened.
func (u *Unit) Opened() int { return int(u.opened.Load()) }

// Stop ends every session, telling the clients, and then the unit.
func (u *Unit) Stop() {
	u.stopping.Store(true)
	u.mu.Lock()
	conns := slices.Collect(maps.Keys(u.conns))
	u.mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
	for _, c := range conns {
		select {
		case <-c.Context().Done():
		case <-time.After(client.CloseTimeout):
		}
	}
	_ = u.listener.Close()
}

// quietListener opens sockets whose closing the listener is never told of. It
// would close its channel of new sessions then, while a session that is just
// opening may still be sent there. So two goroutines stay until the program
// ends.
type quietListener struct{}

func (quietListener) ListenPacket(network, address string) (net.PacketConn, error) {
	c, err := net.ListenPacket(network, address)
	if err != nil {
		return nil, err
	}
	return quietConn{c}, nil
}

type quietConn struct{ net.PacketConn }

func (c quietConn) ReadFrom(b []byte) (int, net.Addr, error) {
	n, addr, err := c.PacketConn.ReadFrom(b)
	if errors.Is(err, net.ErrClosed) {
		select {}
	}
	return n, addr, err
}

func (u *Unit) accept() {
	for {
		c, err := u.listener.Accept()
		if err != nil {
			return
		}
		go u.serve(c.(*raknet.Conn))
	}
}

func (u *Unit) serve(c *raknet.Conn) {
	u.opened.Add(1)
	u.mu.Lock()
	u.conns[c] = true
	u.mu.Unlock()
	done := make(chan struct{})
	defer func() {
		close(done)
		_ = c.Close()
		u.mu.Lock()
		delete(u.conns, c)
		u.mu.Unlock()
	}()
	b := make([]byte, 1500)
	for first := true; ; first = false {
		n, err := c.Read(b)
		if err != nil || u.stopping.Load() {
			return
		}
		if echo := echoOf(b[:n]); echo == nil {
			continue
		} else if _, err := c.Write(echo); err != nil {
			return
		}
		if first {
			go u.tell(c, done)
		}
	}
}

// echoOf is the command as the unit repeats it, or nil for what is not one.
func echoOf(b []byte) []byte {
	frame, err := protocol.ParseFrame(b, false)
	if err != nil {
		return nil
	}
	command, ok := frame.(*protocol.CommandFrame)
	if !ok {
		return nil
	}
	command.FromDevice = true
	if command.Kind == protocol.KindSession {
		command.Trailer = []byte{0xA0, 0x01, 0x01}
	}
	data, err := command.Encode()
	if err != nil {
		return nil
	}
	return data
}

// state is the n-th state, in which the song plays for n seconds.
func state(n uint32) *protocol.StatusFrame {
	fields := make([]string, 19)
	fields[2], fields[4] = strconv.Itoa(int(n)*1000), Song
	return &protocol.StatusFrame{
		FrameHeader: protocol.FrameHeader{
			Class: protocol.ClassControl, Kind: protocol.KindStatus, Seq: n, FromDevice: true,
		},
		Fields: protocol.NewFieldList(playback, fields...),
	}
}

// tell sends the state until done, or until the unit stops: a connection closes
// only once everything sent on it was acknowledged.
func (u *Unit) tell(c net.Conn, done <-chan struct{}) {
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	for n := uint32(1); !u.stopping.Load(); n++ {
		if data, err := state(n).Encode(); err == nil {
			_, _ = c.Write(data)
		}
		select {
		case <-done:
			return
		case <-t.C:
		}
	}
}
