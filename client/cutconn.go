package client

import (
	"context"
	"net"
	"sync"
	"time"
)

// cutDialer opens the sockets of a dial. go-raknet minds only the deadline of
// the context while it looks for the device, so a canceled dial would go on
// until then. This ends its read instead.
type cutDialer struct{}

func (cutDialer) Dial(network, address string) (net.Conn, error) {
	return net.Dial(network, address)
}

func (cutDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	c := &cutConn{Conn: conn}
	// Left in place after the dial: by then cut does nothing.
	context.AfterFunc(ctx, c.cut)
	return c, nil
}

// cutConn is a socket whose reads cut ends, as long as the device has not been
// asked for a connection. From then on go-raknet minds the context itself, and
// has to read on to close the connection cleanly.
type cutConn struct {
	net.Conn

	mu         sync.Mutex
	connecting bool
	wasCut     bool
	deadline   time.Time
}

// datagramFlag marks the packets of a RakNet connection. The ones before it,
// which look for the device, do not have it.
const datagramFlag = 0x80

func (c *cutConn) cut() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.connecting {
		c.wasCut = true
		_ = c.Conn.SetReadDeadline(time.Now())
	}
}

func (c *cutConn) Write(b []byte) (int, error) {
	if len(b) > 0 && b[0]&datagramFlag != 0 {
		c.mu.Lock()
		if !c.connecting {
			c.connecting = true
			if c.wasCut {
				_ = c.Conn.SetReadDeadline(c.deadline)
			}
		}
		c.mu.Unlock()
	}
	return c.Conn.Write(b)
}

func (c *cutConn) SetDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deadline = t
	if c.wasCut && !c.connecting {
		return c.Conn.SetWriteDeadline(t)
	}
	return c.Conn.SetDeadline(t)
}
