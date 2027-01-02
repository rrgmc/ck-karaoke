// Command native is the app without a screen as a C library, for the native apps
// on iOS, macOS and Android. It is package session behind four functions, with
// JSON as the message format.
//
// include/ckcore.h is the C API, and README.md describes the messages. Swift
// and Kotlin never see either: internal/cmd/gennative writes their types and
// methods, and the table of steps here, from the Go types.
//
// Nothing calls from Go into Swift or Kotlin. CKNext waits instead.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/rrgmc/ck-karaoke/flows"
	"github.com/rrgmc/ck-karaoke/i18n"
	"github.com/rrgmc/ck-karaoke/session"
)

// main is never called: an app calls the functions of capi.go.
func main() {}

// answer is what every function returns. Error is set when it failed, and Value
// when it has a result.
type answer struct {
	Value any          `json:"value,omitempty"`
	Error *flows.Error `json:"error,omitempty"`
}

// opened is the value of CKOpen.
type opened struct {
	Session int64 `json:"session"`
}

// step runs one step. s is nil for a step of freeSteps.
type step func(ctx context.Context, s *session.Session, values []byte) (any, error)

// stopWaiting is the one step that is not a method of the session: it ends a
// CKNext that waits, or else the next one, with flows.CodeCanceled. A screen
// that goes away would otherwise keep a thread until something changes.
const stopWaiting = "stopWaiting"

// open is one open session.
type open struct {
	*session.Session
	// stop has a token after stopWaiting.
	stop chan struct{}
}

// sessions are the open sessions by their numbers. A number is never used again.
var sessions = struct {
	sync.Mutex
	last int64
	open map[int64]*open
}{open: map[int64]*open{}}

func find(number int64) (*open, error) {
	sessions.Lock()
	defer sessions.Unlock()
	if s, ok := sessions.open[number]; ok {
		return s, nil
	}
	// It was closed, or there never was one. The app treats both alike.
	return nil, flows.Fail(i18n.English, flows.ErrClosed)
}

func openSession(options string) string {
	return respond("open", func() (any, error) {
		var opts session.Options
		if err := read([]byte(options), &opts); err != nil {
			return nil, err
		}
		opts.Logger = slog.New(newLog(opts.Verbose))
		s, err := session.Open(opts)
		if err != nil {
			return nil, err
		}
		sessions.Lock()
		defer sessions.Unlock()
		sessions.last++
		sessions.open[sessions.last] = &open{Session: s, stop: make(chan struct{}, 1)}
		return opened{sessions.last}, nil
	})
}

func callStep(number int64, name, values string) string {
	return respond(name, func() (any, error) {
		if run, ok := freeSteps[name]; ok {
			return run(context.Background(), nil, []byte(values))
		}
		run, ok := steps[name]
		if !ok && name != stopWaiting {
			return nil, fault(flows.CodeUnknownStep, "there is no step %q", name)
		}
		s, err := find(number)
		if err != nil {
			return nil, err
		}
		if name == stopWaiting {
			select {
			case s.stop <- struct{}{}:
			default:
			}
			return nil, nil
		}
		// The session ends the step when it closes.
		return run(context.Background(), s.Session, []byte(values))
	})
}

func nextUpdate(number int64) string {
	return respond("next", func() (any, error) {
		s, err := find(number)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		defer close(done)
		go func() {
			defer cancel()
			select {
			case <-s.stop:
			case <-done:
			}
		}()
		u, err := s.Next(ctx)
		if errors.Is(err, context.Canceled) {
			return nil, fault(flows.CodeCanceled, "the wait was ended")
		}
		if err != nil {
			return nil, err
		}
		return u, nil
	})
}

func closeSession(number int64) string {
	return respond("close", func() (any, error) {
		s, err := find(number)
		if err != nil {
			return nil, nil
		}
		// It stays in the table until it has closed, so that a second call waits
		// as well.
		defer func() {
			sessions.Lock()
			defer sessions.Unlock()
			delete(sessions.open, number)
		}()
		return nil, s.Close()
	})
}

// respond runs fn and writes its result as JSON. A panic becomes an error,
// because it would end the whole app. It reaches only this goroutine: a panic in
// the background of the session still ends the app.
func respond(name string, fn func() (any, error)) string {
	value, err := safely(name, fn)
	if err != nil {
		return write(answer{Error: flows.Fail(i18n.English, err)})
	}
	return write(answer{Value: value})
}

func safely(name string, fn func() (any, error)) (value any, err error) {
	defer func() {
		if p := recover(); p != nil {
			slog.New(newLog(false)).Error("a step panicked", "step", name, "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
			value, err = nil, fault(flows.CodeInternal, "something went wrong inside the app (%s)", name)
		}
	}()
	return fn()
}

func write(a answer) string {
	var b strings.Builder
	// A backup file is XML, which escaping would make much longer.
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(a); err != nil {
		// Only a type that is no JSON does this, such as a channel.
		return fmt.Sprintf(`{"error":{"code":%q,"said":"the answer cannot be written"}}`, flows.CodeInternal)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// read reads the values of a call. Nothing at all is as good as no values. An
// unknown name is an error, since the app and this library are built together.
func read(values []byte, into any) error {
	if len(bytes.TrimSpace(values)) == 0 {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(values))
	d.DisallowUnknownFields()
	err := d.Decode(into)
	if err == nil {
		if _, end := d.Token(); !errors.Is(end, io.EOF) {
			err = errors.New("something stands after the values")
		}
	}
	if err != nil {
		return fault(flows.CodeBadInput, "the values cannot be read: %v", err)
	}
	return nil
}

func fault(code flows.Code, format string, args ...any) error {
	return &flows.Error{Code: code, Said: fmt.Sprintf(format, args...)}
}
