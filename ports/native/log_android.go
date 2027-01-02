package main

// #cgo LDFLAGS: -llog
// #include <android/log.h>
// #include <stdlib.h>
import "C"

import (
	"bytes"
	"context"
	"log/slog"
	"unsafe"
)

// tag names the app's lines in logcat.
var tag = C.CString("ckcore")

// systemLog writes to Android's log, which has no stderr of an app. Each
// priority has a handler of its own, because the log wants it beside the line.
type systemLog struct {
	debug, info, warn, fail slog.Handler
}

func newLog(verbose bool) slog.Handler {
	to := func(priority C.int) slog.Handler { return textLog(logWriter(priority), verbose) }
	return systemLog{to(C.ANDROID_LOG_DEBUG), to(C.ANDROID_LOG_INFO), to(C.ANDROID_LOG_WARN), to(C.ANDROID_LOG_ERROR)}
}

func (l systemLog) at(level slog.Level) slog.Handler {
	switch {
	case level >= slog.LevelError:
		return l.fail
	case level >= slog.LevelWarn:
		return l.warn
	case level >= slog.LevelInfo:
		return l.info
	}
	return l.debug
}

func (l systemLog) Enabled(ctx context.Context, level slog.Level) bool {
	return l.at(level).Enabled(ctx, level)
}

func (l systemLog) Handle(ctx context.Context, r slog.Record) error {
	return l.at(r.Level).Handle(ctx, r)
}

func (l systemLog) WithAttrs(attrs []slog.Attr) slog.Handler {
	return l.each(func(h slog.Handler) slog.Handler { return h.WithAttrs(attrs) })
}

func (l systemLog) WithGroup(name string) slog.Handler {
	return l.each(func(h slog.Handler) slog.Handler { return h.WithGroup(name) })
}

func (l systemLog) each(change func(slog.Handler) slog.Handler) slog.Handler {
	return systemLog{change(l.debug), change(l.info), change(l.warn), change(l.fail)}
}

// logWriter writes each line with its priority.
type logWriter C.int

func (w logWriter) Write(line []byte) (int, error) {
	text := C.CString(string(bytes.TrimRight(line, "\n")))
	defer C.free(unsafe.Pointer(text))
	C.__android_log_write(C.int(w), tag, text)
	return len(line), nil
}
