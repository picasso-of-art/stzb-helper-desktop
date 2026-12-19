package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"

	"stzbHelper/global"
	"stzbHelper/model"
)

// Version reported to the UI.
const Version = "0.0.1 20261105 新征程"

// Small helpers so the domain files can stay terse.
func responseData(data interface{}) string {
	return global.Response{Data: data}.Success()
}

func responseOK(msg string, data interface{}) string {
	return global.Response{Message: msg, Data: data}.Success()
}

func responseError(msg string) string {
	return global.Response{Message: msg}.Error()
}

// App is the Wails-bound application object. Its only field is the Wails
// context; everything else lives in package-level state.
type App struct {
	ctx context.Context
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	logWriter.SetContext(ctx)
	log.Println("程序启动")


}

// refreshTeamCacheIfStale 启动时按需重建 player_team。
func refreshTeamCacheIfStale() {
	if db == nil {
		return
	}
	var battleMax, teamMax, teamCount int64
	db.Raw("SELECT IFNULL(MAX(time),0) FROM battle_report").Scan(&battleMax)
	db.Raw("SELECT IFNULL(MAX(time),0) FROM player_team").Scan(&teamMax)
	db.Table("player_team").Count(&teamCount)
	if teamCount > 0 && battleMax <= teamMax {
		log.Printf("队伍缓存已是最新: %d 支", teamCount)
		return
	}
	log.Printf("重建队伍缓存: 战报最新=%d 队伍最新=%d 现有=%d 支", battleMax, teamMax, teamCount)
	if err := model.RefreshPlayerTeamCache(); err != nil {
		log.Println("重建队伍缓存失败:", err)
		return
	}
	db.Table("player_team").Count(&teamCount)
	log.Printf("队伍缓存重建完成: %d 支", teamCount)
}

// domReady runs once the webview has loaded. It restores the saved window
// position (when it validates) and then applies the on-screen fallback. There is
// deliberately no periodic watchdog.
func (a *App) domReady(ctx context.Context) {
	go func() {
		// let the window manager finish placing the window first
		time.Sleep(200 * time.Millisecond)
		applySavedPlacement(ctx)
		ensureWindowOnScreen(ctx, "startup")
	}()
	// 窗口图标：exe 没链接图标资源，运行时从 app.ico 设置
	startIconWatcher()
}

// beforeClose persists the window position. It runs while the window still
// exists (OnShutdown is too late: Wails already reports 0,0 there), and the save
// is skipped while the window is minimised because Windows reports a minimised
// window at (-32000, -32000) and restoring that sentinel would put the next
// launch off screen.
func (a *App) beforeClose(ctx context.Context) bool {
	if ctx == nil {
		ctx = a.ctx
	}
	savePlacement(ctx, "beforeClose")
	return false // never prevent the close
}

// windowPlacement reads the current window geometry, if the runtime answers.
func windowPlacement(ctx context.Context) (x, y, w, h int, screens []screenRect, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	x, y = runtime.WindowGetPosition(ctx)
	w, h = runtime.WindowGetSize(ctx)
	screens = screenRects(ctx)
	return x, y, w, h, screens, true
}

// ensureWindowOnScreen restores a minimised window and re-centres it when it is
// off screen. reason only annotates the log line.
func ensureWindowOnScreen(ctx context.Context, reason string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("窗口位置校正失败(%s): %v", reason, r)
		}
	}()

	minimised := runtime.WindowIsMinimised(ctx)
	if minimised {
		runtime.WindowUnminimise(ctx)
	}

	x, y, w, h, screens, _ := windowPlacement(ctx)

	if needsCentering(x, y, w, h, screens) {
		runtime.WindowCenter(ctx)
		runtime.WindowShow(ctx)
		nx, ny := runtime.WindowGetPosition(ctx)
		log.Printf("窗口位置异常(%s): x=%d y=%d size=%dx%d, 已重置为屏幕居中 -> x=%d y=%d",
			reason, x, y, w, h, nx, ny)
		x, y = nx, ny
	} else if minimised {
		log.Printf("窗口位置(%s): x=%d y=%d size=%dx%d (已从最小化恢复)", reason, x, y, w, h)
	} else {
		log.Printf("窗口位置(%s): x=%d y=%d size=%dx%d", reason, x, y, w, h)
	}

	runtime.WindowShow(ctx)

	// remember a known-good geometry so shutdown can still save a position even
	// when the live window can no longer be queried
	if x >= 0 && y >= 0 && w > 0 && h > 0 {
		cachePlacement(windowState{X: x, Y: y, Width: w, Height: h})
	}
}

// screenRect is the part of a display's geometry the fallback cares about.
type screenRect struct {
	Width  int
	Height int
}

// needsCentering reports whether a window at (x,y) with size (w,h) must be
// re-centred.
//
// Negative coordinates are the classic "restored at -32000,-32000" case (a
// minimised or stale placement) and are always treated as invalid. Wails does
// not expose display origins, so the out-of-bounds check only runs when there is
// exactly one display - with more than one we cannot tell a second monitor from
// an off-screen position and must not move the user's window.
func needsCentering(x, y, w, h int, screens []screenRect) bool {
	if x < 0 || y < 0 {
		return true
	}
	if w <= 0 || h <= 0 {
		return false
	}
	if len(screens) != 1 {
		return false
	}
	s := screens[0]
	if s.Width <= 0 || s.Height <= 0 {
		return false
	}
	cx, cy := x+w/2, y+h/2
	return cx > s.Width || cy > s.Height
}

// -----------------------------------------------------------------------------
// basics
// -----------------------------------------------------------------------------

func (a *App) GetVersion() string {
	return global.Response{Data: Version}.Success()
}

func (a *App) Greet(name string) string {
	return global.Response{Message: "Hello " + name + ", It's show time!", Data: name}.Success()
}

func (a *App) GetLogs() string {
	return global.Response{Data: logWriter.GetLogs()}.Success()
}

// CheckNpcap reports whether wpcap.dll (Npcap) can be loaded. The UI gates the
// whole app behind this.
func (a *App) CheckNpcap() string {
	dll := &windows.LazyDLL{Name: "wpcap.dll", System: true}
	err := dll.Load()
	installed := err == nil
	log.Printf("Npcap installed: %v", installed)
	return global.Response{Data: map[string]bool{"installed": installed}}.Success()
}

// -----------------------------------------------------------------------------
// database selection
// -----------------------------------------------------------------------------

// GetDbList lists the *.db stems sitting next to the executable.
func (a *App) GetDbList() string {
	exe, err := os.Executable()
	if err != nil {
		return global.Response{Message: "获取程序路径失败: " + err.Error()}.Error()
	}
	entries, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		return global.Response{Message: "读取目录失败: " + err.Error()}.Error()
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".db") {
			continue
		}
		names = append(names, strings.TrimSuffix(name, ".db"))
	}
	return global.Response{Data: names}.Success()
}

// CreateDb creates (or opens) a database and selects it.
func (a *App) CreateDb(name string) string {
	if strings.TrimSpace(name) == "" {
		return global.Response{Message: "数据库名称不能为空"}.Error()
	}
	d := model.InitDB(name)
	if d == nil {
		return global.Response{Message: "创建数据库失败"}.Error()
	}
	db = d
	dbName = name
	go refreshTeamCacheIfStale()
	return global.Response{Message: "创建成功"}.Success()
}

// SelectDb switches to an existing database.
func (a *App) SelectDb(name string) string {
	if strings.TrimSpace(name) == "" {
		return global.Response{Message: "数据库名称不能为空"}.Error()
	}
	d := model.InitDB(name)
	if d == nil {
		return global.Response{Message: "连接数据库失败"}.Error()
	}
	db = d
	dbName = name
	go refreshTeamCacheIfStale()
	return global.Response{Message: "连接成功"}.Success()
}
