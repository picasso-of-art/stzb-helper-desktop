package global

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MaxLogEntries bounds the in-memory log ring so a long capture session cannot
// exhaust memory. The log page only ever shows the tail.
const MaxLogEntries = 2000

// LogWriter is installed via log.SetOutput so every log line from anywhere in
// the program is also visible in the app's log page.
//
// Recovered layout: {ctx context.Context; mu sync.RWMutex; entries []string}
// Recovered Write: fmt.Sprintf("[%s] %s", time.Now().Format("2006-01-02 15:04:05"), p)
type LogWriter struct {
	ctx     context.Context
	mu      sync.RWMutex
	entries []string
}

func (w *LogWriter) SetContext(ctx context.Context) {
	w.mu.Lock()
	w.ctx = ctx
	w.mu.Unlock()
}

func (w *LogWriter) Write(p []byte) (int, error) {
	line := fmt.Sprintf("[%s] %s", time.Now().Format("2006-01-02 15:04:05"), string(p))

	w.mu.Lock()
	w.entries = append(w.entries, line)
	if len(w.entries) > MaxLogEntries {
		drop := len(w.entries) - MaxLogEntries
		w.entries = append([]string(nil), w.entries[drop:]...)
	}
	w.mu.Unlock()

	return len(p), nil
}

func (w *LogWriter) GetLogs() []string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	out := make([]string, len(w.entries))
	copy(out, w.entries)
	return out
}

func (w *LogWriter) Clear() {
	w.mu.Lock()
	w.entries = nil
	w.mu.Unlock()
}
