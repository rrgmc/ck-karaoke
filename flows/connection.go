package flows

import (
	"errors"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/i18n"
)

// Tone is how a sentence is meant.
type Tone string

const (
	ToneInfo Tone = "info"
	ToneGood Tone = "good"
	ToneWarn Tone = "warn"
	ToneBad  Tone = "bad"
)

// Said is a sentence to show for a moment, such as a toast.
type Said struct {
	Tone Tone   `json:"tone"`
	Text string `json:"text"`
}

// Reason is why the karaoke machine is not available.
type Reason string

const (
	ReasonBusy        Reason = "busy"
	ReasonUnreachable Reason = "unreachable"
	// ReasonAway: the queue manager answers, but the unit is not connected
	// to it.
	ReasonAway         Reason = "away"
	ReasonQueueManager Reason = "queue-manager"
	// ReasonSearching and ReasonSearchingQueue: nothing has been found yet, a
	// unit or a queue manager.
	ReasonSearching      Reason = "searching"
	ReasonSearchingQueue Reason = "searching-queue"
)

// ReasonOf classifies why a backend is unavailable, so the apps can say
// "busy" rather than a generic "offline". It is empty for a nil error.
func ReasonOf(err error) Reason {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, client.ErrBusy):
		return ReasonBusy
	case errors.Is(err, ErrAway):
		return ReasonAway
	case errors.Is(err, ErrQueueManager):
		return ReasonQueueManager
	case errors.Is(err, ErrNoDevice):
		return ReasonSearching
	case errors.Is(err, ErrNoQueueManager):
		return ReasonSearchingQueue
	default:
		return ReasonUnreachable
	}
}

// Connection is whether the karaoke machine is there.
type Connection struct {
	Online bool `json:"online"`
	// Address is where the machine is, or was last. Empty while none is known.
	Address string `json:"address"`
	Reason  Reason `json:"reason"`
	// Said tells what is wrong, and is empty while online.
	Said string `json:"said"`
	// Title names the state for a screen reader, and Hint says it in a few
	// words more.
	Title string `json:"title"`
	Hint  string `json:"hint"`
}

// Connection describes the backend's connection now.
func (f Flows) Connection() Connection {
	return ConnectionOf(f.Lang, f.Backend.Online(), f.Backend.Addr(), f.Backend.LastError())
}

// ConnectionOf words a connection state. err is why the backend is not online.
func ConnectionOf(lang i18n.Lang, online bool, addr string, err error) Connection {
	c := Connection{Online: online, Address: addr}
	if online {
		c.Title, c.Hint = lang.T("Connected"), lang.T("Connected to the karaoke device")
		return c
	}
	c.Reason = ReasonOf(err)
	c.Said = OfflineText(lang, c.Reason, addr)
	c.Title, c.Hint = lang.T("Disconnected"), lang.T("No connection to the karaoke device")
	return c
}

// OfflineText says why the machine at addr is not available.
func OfflineText(lang i18n.Lang, reason Reason, addr string) string {
	switch reason {
	case ReasonBusy:
		return lang.T("Device busy — it serves two clients at once, so a slot may be taken by another remote — retrying %s", addr)
	case ReasonSearching:
		return lang.T("Looking for a karaoke device on this network…")
	case ReasonSearchingQueue:
		return lang.T("Looking for the queue manager on this network…")
	case ReasonUnreachable:
		return lang.T("Device unreachable — retrying %s", addr)
	case ReasonQueueManager:
		return lang.T("Queue manager unreachable — retrying %s", addr)
	case ReasonAway:
		return lang.T("The karaoke machine is not connected to the queue manager at %s", addr)
	}
	return lang.T("Device offline — retrying %s", addr)
}

// ConnectionNotice is what to tell when the connection comes up or goes down.
// It reports false when the change is not worth a notice.
func ConnectionNotice(lang i18n.Lang, online bool, reason error) (Said, bool) {
	switch {
	case online:
		return Said{ToneGood, lang.T("Device connected")}, true
	case errors.Is(reason, client.ErrBusy):
		// Worth spelling out: the usual cause is another remote still holding
		// the single connection slot.
		return Said{ToneBad, lang.T("Device is busy — it allows one connection at a time. Close any other remote.")}, true
	case errors.Is(reason, ErrAway):
		return Said{ToneWarn, lang.T("The karaoke machine is not connected to the queue manager.")}, true
	case errors.Is(reason, ErrQueueManager):
		return Said{ToneWarn, lang.T("Queue manager unreachable — retrying")}, true
	case errors.Is(reason, ErrNoDevice), errors.Is(reason, ErrNoQueueManager):
		// The connection state already says the app is looking; a notice on
		// top of it on every start with no device nearby is noise.
		return Said{}, false
	case reason != nil:
		return Said{ToneWarn, lang.T("Device unreachable — retrying")}, true
	default:
		return Said{ToneWarn, lang.T("Device disconnected — reconnecting")}, true
	}
}
