package webui

import (
	"log/slog"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/protocol"
)

// The backend types live in package flows, which the native apps share. These
// names are the same types.
type (
	Backend      = flows.Backend
	Capabilities = flows.Capabilities
	Singer       = flows.Singer
	Me           = flows.Me
	MyRequest    = flows.MyRequest
	Host         = flows.Host
	HostView     = flows.HostView
	HostRequest  = flows.HostRequest
	HostSinger   = flows.HostSinger
	Setup        = flows.Setup
	SetupInfo    = flows.SetupInfo
	Status       = flows.Status
	Queue        = flows.Queue
	QueueEntry   = flows.QueueEntry
	Device       = flows.Device
	Resolver     = flows.Resolver
)

// The errors of package flows, under their names here.
var (
	ErrOffline         = flows.ErrOffline
	ErrNoDevice        = flows.ErrNoDevice
	ErrNameRequired    = flows.ErrNameRequired
	ErrRequestsClosed  = flows.ErrRequestsClosed
	ErrWrongCode       = flows.ErrWrongCode
	ErrNotAcknowledged = flows.ErrNotAcknowledged
	ErrQueueManager    = flows.ErrQueueManager
	ErrNoQueueManager  = flows.ErrNoQueueManager
	ErrAway            = flows.ErrAway
	ErrNeedsCode       = flows.ErrNeedsCode
	ErrUnsupported     = flows.ErrUnsupported
)

// The time limits of a Device; see package flows.
const (
	StaleAfter  = flows.StaleAfter
	DialTimeout = flows.DialTimeout
)

// NewDevice returns a Device for addr; see flows.NewDevice.
func NewDevice(addr string, identity protocol.Identity, logger *slog.Logger, onStatus func(*protocol.Status)) *Device {
	return flows.NewDevice(addr, identity, logger, onStatus)
}

// UnitBackend drives the pages from a RakNet session to the unit.
func UnitBackend(dev *Device) Backend { return unitBackend{Unit: flows.NewUnit(dev), dev: dev} }

// unitBackend is flows.Unit with its session at hand.
type unitBackend struct {
	flows.Unit
	dev *Device
}
