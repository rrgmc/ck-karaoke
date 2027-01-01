// Package updates tells the people who use an app that a newer release is out.
//
// It keeps the state of personal-ai-shared's updatecheck module in a file and
// runs its checks. It only notifies: the system's browser downloads the
// release. A Checker serves one app; the pages and the tray show what it knows.
//
// Copies that an app store distributes are built without the check; see
// Included.
package updates

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/RangelReale/personal-ai-shared/go/updatecheck"

	"github.com/rrgmc/ck-karaoke/version"
)

// Update is a newer version to tell the user about.
type Update = updatecheck.Update

// App is one of the apps that a release holds. They share a version, but each
// has a manifest of its own, because a manifest has one download per platform.
type App struct {
	// Name is the app's name for the User-Agent of the request.
	Name string
	// Manifest is the manifest's file name on the release page.
	// .github/update-manifests.sh writes the files.
	Manifest string
}

// The apps of a release.
var (
	Karaoke      = App{Name: "ck-karaoke", Manifest: "update.json"}
	QueueRemote  = App{Name: "ck-queue-remote", Manifest: "update-ck-queue-remote.json"}
	QueueManager = App{Name: "ck-queue-manager", Manifest: "update-ck-queue-manager.json"}
)

// An automatic check waits for the app to settle, and is then tried again
// while the app stays open. The module fetches at most once a day.
const (
	startDelay = 10 * time.Second
	interval   = 6 * time.Hour
)

// Options is what a Checker needs.
type Options struct {
	App App
	// File keeps the state between runs.
	File string
	// Logger receives failures, which an automatic check does not show.
	Logger *slog.Logger
	// DNS lists the DNS servers to ask, as IP addresses. Empty means the
	// system's. Android needs them, because Go finds none there.
	DNS []string

	// Version and URL override the running version and the manifest, for tests.
	Version, URL string
}

// kept is the state file. Found outlives the run that found it, so the notice
// is still there when the app opens again within the day.
type kept struct {
	updatecheck.State
	Found *Update `json:"found,omitempty"`
}

// Checker checks for newer versions of one app. Its methods are safe for
// concurrent use.
type Checker struct {
	file   string
	logger *slog.Logger
	opts   updatecheck.Options

	// checking lets one check run at a time.
	checking sync.Mutex

	mu       sync.Mutex
	kept     kept
	onChange func()
}

// New reads the kept state and returns a Checker. It fetches nothing until Run
// or CheckNow.
func New(o Options) *Checker {
	if o.Version == "" {
		o.Version = version.Version
	}
	if o.URL == "" {
		o.URL = manifestURL(o.App)
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	c := &Checker{
		file:   o.File,
		logger: o.Logger,
		opts: updatecheck.Options{
			AppName: o.App.Name, CurrentVersion: o.Version, ManifestURL: o.URL, Client: clientFor(o.DNS),
		},
		kept: kept{State: updatecheck.DefaultState()},
	}
	if raw, err := os.ReadFile(o.File); err == nil {
		k := kept{State: updatecheck.DefaultState()}
		if err := json.Unmarshal(raw, &k); err != nil {
			c.logger.Warn("the update check's state is unusable; starting again", "error", err)
		} else {
			c.kept = k
		}
	}
	// The app may have been updated since.
	if f := c.kept.Found; f != nil {
		if order, ok := updatecheck.CompareVersions(f.Version, o.Version); !ok || order <= 0 {
			c.kept.Found = nil
		}
	}
	return c
}

// Run checks automatically until ctx ends.
func (c *Checker) Run(ctx context.Context) {
	timer := time.NewTimer(startDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			c.check(ctx, updatecheck.Automatic)
			timer.Reset(interval)
		}
	}
}

// CheckNow checks at once, also when automatic checks are off. It returns the
// newer version, or nil when there is none.
func (c *Checker) CheckNow(ctx context.Context) (*Update, error) {
	r := c.check(ctx, updatecheck.Manual)
	return r.Update, r.Err
}

func (c *Checker) check(ctx context.Context, t updatecheck.Trigger) updatecheck.Result {
	c.checking.Lock()
	defer c.checking.Unlock()
	c.mu.Lock()
	before := c.kept.State
	c.mu.Unlock()

	r := fetch(ctx, c.opts, before, t)
	switch r.Outcome {
	case updatecheck.NotDue:
		return r
	case updatecheck.Failed:
		if ctx.Err() == nil {
			c.logger.Warn("cannot check for a newer version", "error", r.Err)
		}
		return r
	case updatecheck.UpdateAvailable:
		c.logger.Info("a newer version is out", "version", r.Update.Version)
	}
	c.change(func(k *kept) {
		// Only these two: the user may have changed the rest meanwhile.
		k.LastCheck = r.State.LastCheck
		k.Found = r.Update
	})
	return r
}

// Available is the newer version to tell the user about, or nil.
func (c *Checker) Available() *Update {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kept.Found
}

// Enabled reports whether automatic checks are on.
func (c *Checker) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kept.Enabled
}

// Version is the running version.
func (c *Checker) Version() string { return c.opts.CurrentVersion }

// SetEnabled turns automatic checks on or off.
func (c *Checker) SetEnabled(on bool) {
	c.change(func(k *kept) { k.Enabled = on })
}

// Skip hides the newer version from now on. A later one is shown again.
func (c *Checker) Skip() {
	c.change(func(k *kept) {
		if k.Found != nil {
			k.SkippedVersion = k.Found.Version
			k.Found = nil
		}
	})
}

// Later hides the newer version until the next automatic check, a day after
// the last one.
func (c *Checker) Later() {
	c.change(func(k *kept) { k.Found = nil })
}

// OnChange sets a function to call after the state changed. Nil removes it.
func (c *Checker) OnChange(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onChange = fn
}

func (c *Checker) change(edit func(*kept)) {
	c.mu.Lock()
	edit(&c.kept)
	// Saved under the lock, so two changes are written in order.
	if err := save(c.file, c.kept); err != nil {
		c.logger.Warn("cannot keep the update check's state", "error", err)
	}
	fn := c.onChange
	c.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// save writes through a temporary file, so a start never reads half of it.
func save(path string, k kept) error {
	raw, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".updates-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(append(raw, '\n'))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// Link is where the notice's download button goes: the download for this
// platform, or the release page when there is none.
func Link(u *Update) string {
	if u.Asset != nil {
		return u.Asset.URL
	}
	return u.URL
}
