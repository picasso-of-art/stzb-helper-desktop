package main

import (
	"os"
	"testing"
)

// TestShouldSavePlacement is the core of the fix: a minimised window is reported
// at (-32000,-32000) by Windows and that sentinel must never be persisted.
func TestShouldSavePlacement(t *testing.T) {
	cases := []struct {
		name      string
		minimised bool
		x, y      int
		want      bool
	}{
		{"normal", false, 160, 90, true},
		{"normal-at-origin", false, 0, 0, true},
		{"minimised-sentinel", true, -32000, -32000, false},
		{"minimised-but-positive-coords", true, 160, 90, false},
		{"negative-x-not-minimised", false, -5, 90, false},
		{"negative-y-not-minimised", false, 160, -1, false},
	}
	for _, c := range cases {
		if got := shouldSavePlacement(c.minimised, c.x, c.y); got != c.want {
			t.Errorf("%s: shouldSavePlacement(%v,%d,%d) = %v, want %v",
				c.name, c.minimised, c.x, c.y, got, c.want)
		}
	}
}

// TestWindowStateRoundTrip checks the config file is valid JSON and reloads.
func TestWindowStateRoundTrip(t *testing.T) {
	t.Cleanup(func() { os.Remove(windowStatePath()) })
	os.Remove(windowStatePath())

	// nothing saved yet
	if _, ok := loadWindowState(); ok {
		t.Fatal("expected no saved state")
	}

	want := windowState{X: 120, Y: 60, Width: 1600, Height: 900, SavedAt: "2026-11-05 19:00:00"}
	if err := saveWindowState(want); err != nil {
		t.Fatalf("saveWindowState: %v", err)
	}

	got, ok := loadWindowState()
	if !ok {
		t.Fatal("state not reloaded")
	}
	if got != want {
		t.Fatalf("round trip mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	t.Logf("state file: %s -> %+v", windowStatePath(), got)

	// a corrupt file must be rejected, not panic
	if err := os.WriteFile(windowStatePath(), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := loadWindowState(); ok {
		t.Fatal("corrupt state should be rejected")
	}
}
