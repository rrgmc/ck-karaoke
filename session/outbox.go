package session

import (
	"slices"
	"sync"
)

// outbox holds the kinds of updates that wait for the screen, in the order in
// which they changed first. It holds no state: what is told is read when it is
// taken, so a slow or frozen screen gets the present and no backlog.
type outbox struct {
	// wake has a token while something may wait.
	wake chan struct{}

	mu      sync.Mutex
	waiting []Kind
}

func newOutbox() *outbox { return &outbox{wake: make(chan struct{}, 1)} }

// put adds kinds that changed.
func (o *outbox) put(kinds ...Kind) {
	o.mu.Lock()
	for _, k := range kinds {
		if !slices.Contains(o.waiting, k) {
			o.waiting = append(o.waiting, k)
		}
	}
	o.mu.Unlock()
	o.ring()
}

func (o *outbox) ring() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

// take removes the first kind, or reports that none waits.
func (o *outbox) take() (Kind, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.waiting) == 0 {
		return "", false
	}
	k := o.waiting[0]
	o.waiting = slices.Delete(o.waiting, 0, 1)
	if len(o.waiting) > 0 {
		o.ring()
	}
	return k, true
}
