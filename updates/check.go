//go:build !ios && !store

package updates

import (
	"context"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/RangelReale/personal-ai-shared/go/updatecheck"
)

// Included reports whether this build can check for newer versions.
//
// The iOS apps and the Google Play bundles cannot. Google Play forbids an app it
// distributes to update itself in another way, and the App Store forbids dormant
// features, so the code is left out there, not only switched off. GOOS=ios and
// the build tag "store" do that.
const Included = true

// URLEnv names an environment variable that points the checks at another
// manifest, a URL or a file:// URL. It is for testing.
const URLEnv = "CK_UPDATE_URL"

const latest = "https://github.com/rrgmc/ck-karaoke/releases/latest/download/"

func manifestURL(app App) string {
	if u := os.Getenv(URLEnv); u != "" {
		return u
	}
	return latest + app.Manifest
}

func fetch(ctx context.Context, o updatecheck.Options, s updatecheck.State, t updatecheck.Trigger) updatecheck.Result {
	return updatecheck.Check(ctx, o, s, t)
}

// clientFor returns a client that resolves names with the given DNS servers,
// or nil, for the default one, when there are none.
func clientFor(dns []string) *http.Client {
	if len(dns) == 0 {
		return nil
	}
	var mu sync.Mutex
	next := 0
	resolver := &net.Resolver{
		PreferGo: true,
		// The resolver dials again after a failure, which moves to the next
		// server.
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			mu.Lock()
			server := dns[next%len(dns)]
			next++
			mu.Unlock()
			var d net.Dialer
			return d.DialContext(ctx, network, net.JoinHostPort(server, "53"))
		},
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, Resolver: resolver}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = dialer.DialContext
	return &http.Client{Transport: transport}
}
