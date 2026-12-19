package main

import (
	"io"
	"os"
	"path/filepath"
)

// openLogFile appends to stzbHelper.log next to the executable.
//
// Logs stay available in the 运行日志 page; mirroring them to a file makes it
// possible to diagnose startup problems (window placement, capture, ...) after
// the fact, which is impossible with an in-memory ring alone.
func openLogFile() io.Writer {
	exe, err := os.Executable()
	if err != nil {
		return io.Discard
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(exe), "stzbHelper.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return io.Discard
	}
	return f
}
