package session

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/rrgmc/ck-karaoke/client"
	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/queue/remote"
)

// queueSearch is how long one mDNS search for a queue manager listens, and
// queueSweep how long one sweep of the local networks may take.
const (
	queueSearch = 3 * time.Second
	queueSweep  = 10 * time.Second
)

// Search finds the device on the network; see client.Resolve.
type Search func(context.Context) (string, []client.Device, error)

// DeviceResolver is the device session's search. It keeps the current address
// when the device still answers there, and remembers whatever it settles on in
// lastAddrFile, unless that is empty.
func DeviceResolver(search Search, lastAddrFile string, logger *slog.Logger) flows.Resolver {
	return func(ctx context.Context, current string) (string, error) {
		device, found, err := search(ctx)
		if err != nil {
			return "", err
		}
		for _, d := range found {
			if d.Addr == current {
				device = current
				break
			}
		}
		if lastAddrFile != "" {
			RememberAddr(lastAddrFile, device, logger)
		}
		logFound(logger, device, found)
		return device, nil
	}
}

// logFound reports what a search found.
func logFound(logger *slog.Logger, device string, found []client.Device) {
	switch {
	case len(found) == 1:
		logger.Info("found device", "addr", device, "info", found[0].Info.String())
	case len(found) > 1:
		others := make([]string, 0, len(found)-1)
		for _, d := range found {
			if d.Addr != device {
				others = append(others, d.Addr)
			}
		}
		logger.Info("found several devices", "using", device, "others", strings.Join(others, ", "))
	}
}

// queueResolver is the queue backend's search. It keeps the current address
// while the queue manager answers there, and remembers whatever it settles on.
func queueResolver(cfg Config, logger *slog.Logger) remote.Resolver {
	search := remote.Browse
	timeout := queueSearch
	if cfg.QueueSweep {
		search = func(ctx context.Context, t time.Duration) ([]remote.Found, error) {
			return remote.SweepNetworks(ctx, t, cfg.SweepNetworks)
		}
		timeout = queueSweep
	}
	if cfg.DiscoverTimeout > 0 {
		timeout = cfg.DiscoverTimeout
	}
	return func(ctx context.Context, current string) (string, error) {
		if current != "" {
			if _, err := remote.Check(ctx, current); err == nil {
				return current, nil
			}
		}
		found, err := search(ctx, timeout)
		if err != nil {
			return "", err
		}
		base := found[0].URL
		for _, f := range found {
			if f.URL == current {
				base = current
			}
		}
		logger.Info("found the queue manager", "addr", base, "name", found[0].Name, "others", len(found)-1)
		if cfg.LastAddrFile != "" {
			if u, err := url.Parse(base); err == nil {
				RememberAddr(cfg.LastAddrFile, u.Host, logger)
			}
		}
		return base, nil
	}
}
