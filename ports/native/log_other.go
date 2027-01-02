//go:build !android

package main

import (
	"log/slog"
	"os"
)

// newLog writes to stderr, which Xcode's console and Console.app show.
func newLog(verbose bool) slog.Handler { return textLog(os.Stderr, verbose) }
