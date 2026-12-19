package main

import "testing"

// TestNeedsCentering covers the startup window-placement fallback: negative
// coordinates (the -32000 minimised/stale case) must be re-centred, while a
// window already inside a display must be left alone.
func TestNeedsCentering(t *testing.T) {
	single := []screenRect{{Width: 1920, Height: 1080}}
	dual := []screenRect{{Width: 1920, Height: 1080}, {Width: 2560, Height: 1440}}

	cases := []struct {
		name    string
		x, y    int
		w, h    int
		screens []screenRect
		want    bool
	}{
		{"normal", 160, 90, 1600, 900, single, false},
		{"origin", 0, 0, 1600, 900, single, false},
		{"minimised-sentinel", -32000, -32000, 160, 28, single, true},
		{"negative-x", -1, 200, 1600, 900, single, true},
		{"negative-y", 200, -1, 1600, 900, single, true},
		{"right-of-screen", 2000, 100, 1600, 900, single, true},
		{"below-screen", 200, 1500, 1600, 900, single, true},
		// with two displays the origins are unknown, so never second-guess
		{"secondary-monitor", 2000, 100, 1600, 900, dual, false},
		{"unknown-geometry", 5000, 5000, 1600, 900, nil, false},
		{"zero-size", 5000, 5000, 0, 0, single, false},
	}

	for _, c := range cases {
		got := needsCentering(c.x, c.y, c.w, c.h, c.screens)
		if got != c.want {
			t.Errorf("%s: needsCentering(%d,%d,%d,%d) = %v, want %v",
				c.name, c.x, c.y, c.w, c.h, got, c.want)
		}
	}
}
