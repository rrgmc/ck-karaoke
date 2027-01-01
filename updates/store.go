//go:build ios || store

package updates

import (
	"context"
	"errors"
	"net/http"

	"github.com/RangelReale/personal-ai-shared/go/updatecheck"
)

// Included is false: an app store keeps this copy up to date. See check.go.
const Included = false

func manifestURL(App) string { return "" }

func clientFor([]string) *http.Client { return nil }

func fetch(_ context.Context, _ updatecheck.Options, s updatecheck.State, _ updatecheck.Trigger) updatecheck.Result {
	return updatecheck.Result{Outcome: updatecheck.Failed, State: s, Err: errors.New("this copy does not check for newer versions")}
}
