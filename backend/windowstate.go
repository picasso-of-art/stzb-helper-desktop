package main

// windowstate.go persists the window position between runs.
//
// The guard is the important part: Windows reports a minimised window at
// (-32000, -32000), so writing the position unconditionally would persist that
// sentinel and the next launch would restore the window off screen. Both the
// "minimised" flag and negative coordinates are therefore rejected before
// anything is written.

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// windowState is the on-disk placement record.
type windowState struct {
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	SavedAt string `json:"saved_at"`
}

// windowStatePath is <exe dir>/window_state.json.
func windowStatePath() string {
	exe, err := os.Executable()
	if err != nil {
		return "window_state.json"
	}
	return filepath.Join(filepath.Dir(exe), "window_state.json")
}

// shouldSavePlacement decides whether a placement may be persisted.
//
// It returns false when the window is minimised (Windows has replaced the real
// coordinates with the -32000 sentinel) and when the coordinates are negative
// for any other reason.
func shouldSavePlacement(minimised bool, x, y int) bool {
	if minimised {
		return false
	}
	if x < 0 || y < 0 {
		return false
	}
	return true
}

// loadWindowState reads the saved placement, if any.
func loadWindowState() (windowState, bool) {
	var st windowState
	data, err := os.ReadFile(windowStatePath())
	if err != nil {
		return st, false
	}
	if err := json.Unmarshal(data, &st); err != nil {
		log.Println("窗口位置配置解析失败:", err)
		return st, false
	}
	return st, true
}

// saveWindowState writes the placement record.
func saveWindowState(st windowState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(windowStatePath(), data, 0o644)
}

// The window geometry cannot always be read: during shutdown Wails divides by a
// DPI scale factor that has already been reset, which panics with "integer
// divide by zero". Each read is therefore isolated, and the last good geometry
// is cached so a torn-down window still saves a sane position.
var (
	placementMu     sync.RWMutex
	cachedPlacement windowState
)

func cachePlacement(st windowState) {
	placementMu.Lock()
	cachedPlacement = st
	placementMu.Unlock()
}

func cachedPl() (windowState, bool) {
	placementMu.RLock()
	defer placementMu.RUnlock()
	return cachedPlacement, cachedPlacement.Width > 0 && cachedPlacement.Height > 0
}

func safeMinimised(ctx context.Context) (value, ok bool) {
	ok = true
	func() {
		defer func() {
			if r := recover(); r != nil {
				ok = false
			}
		}()
		value = runtime.WindowIsMinimised(ctx)
	}()
	return value, ok
}

func safePosition(ctx context.Context) (x, y int, ok bool) {
	ok = true
	func() {
		defer func() {
			if r := recover(); r != nil {
				ok = false
			}
		}()
		x, y = runtime.WindowGetPosition(ctx)
	}()
	return x, y, ok
}

func safeSize(ctx context.Context) (w, h int, ok bool) {
	ok = true
	func() {
		defer func() {
			if r := recover(); r != nil {
				ok = false
			}
		}()
		w, h = runtime.WindowGetSize(ctx)
	}()
	return w, h, ok
}

// savePlacement is the single write path for the window position.
//
// Guard (requested fix): a minimised window is reported by Windows at
// (-32000,-32000); that sentinel is never written. If the geometry cannot be
// read because the window is already being destroyed, the last cached placement
// is used instead so a normal close still remembers the position.
func savePlacement(ctx context.Context, reason string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("保存窗口位置失败(%s): %v", reason, r)
		}
	}()
	if ctx == nil {
		return
	}

	minimised, okMin := safeMinimised(ctx)
	x, y, okPos := safePosition(ctx)
	w, h, okSize := safeSize(ctx)

	if !okMin || !okPos {
		// window already torn down: fall back to the last good geometry
		if c, ok := cachedPl(); ok {
			x, y, w, h = c.X, c.Y, c.Width, c.Height
			minimised = false
			okSize = true
			log.Printf("窗口已销毁, 使用缓存的窗口位置(%s): x=%d y=%d size=%dx%d", reason, x, y, w, h)
		}
	}

	if !okSize || w <= 0 || h <= 0 {
		if c, ok := cachedPl(); ok {
			w, h = c.Width, c.Height
		}
	}

	// the guard: never persist the -32000 marker of a minimised window
	if !shouldSavePlacement(minimised, x, y) {
		log.Printf("跳过保存窗口位置(%s): 最小化=%v x=%d y=%d", reason, minimised, x, y)
		return
	}
	if w <= 0 || h <= 0 {
		log.Printf("跳过保存窗口位置(%s): 无有效窗口尺寸", reason)
		return
	}

	st := windowState{X: x, Y: y, Width: w, Height: h, SavedAt: time.Now().Format("2006-01-02 15:04:05")}
	if err := saveWindowState(st); err != nil {
		log.Println("保存窗口位置失败:", err)
		return
	}
	cachePlacement(st)
	log.Printf("已保存窗口位置(%s): x=%d y=%d size=%dx%d", reason, x, y, w, h)
}

// applySavedPlacement restores the saved position, rejecting anything that did
// not survive validation (negative coordinates or an off-screen placement).
func applySavedPlacement(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("恢复窗口位置失败: %v", r)
		}
	}()

	st, ok := loadWindowState()
	if !ok {
		return
	}
	if st.X < 0 || st.Y < 0 {
		log.Printf("忽略非法的窗口位置配置: x=%d y=%d", st.X, st.Y)
		return
	}
	if needsCentering(st.X, st.Y, st.Width, st.Height, screenRects(ctx)) {
		log.Printf("忽略越界的窗口位置配置: x=%d y=%d size=%dx%d", st.X, st.Y, st.Width, st.Height)
		return
	}

	runtime.WindowSetPosition(ctx, st.X, st.Y)
	log.Printf("已恢复窗口位置: x=%d y=%d", st.X, st.Y)
}

// screenRects collects the usable display geometry.
func screenRects(ctx context.Context) []screenRect {
	var out []screenRect
	if all, err := runtime.ScreenGetAll(ctx); err == nil {
		for _, s := range all {
			sr := screenRect{Width: s.Size.Width, Height: s.Size.Height}
			if sr.Width <= 0 {
				sr.Width = s.Width
			}
			if sr.Height <= 0 {
				sr.Height = s.Height
			}
			out = append(out, sr)
		}
	}
	return out
}
