package main

// winicon.go applies the app icon to the running window.
//
// The exe itself is linked without an icon resource, so Windows would fall back
// to the default Go/Wails icon. Loading app.ico (shipped next to the exe) and
// sending WM_SETICON gives the titlebar, taskbar and Alt-Tab a proper icon
// without needing a .syso resource object.

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmSetIcon  = 0x0080
	iconSmall  = 0
	iconBig    = 1
	imageIcon  = 1
	lrLoadFile = 0x0010
)

// applyWindowIcon retries for a short while, because the window may not exist
// yet when it is first called.
func applyWindowIcon() {
	var user32 = windows.NewLazySystemDLL("user32.dll")
	enumWindows := user32.NewProc("EnumWindows")
	getPID := user32.NewProc("GetWindowThreadProcessId")
	getText := user32.NewProc("GetWindowTextW")
	loadImage := user32.NewProc("LoadImageW")
	sendMessage := user32.NewProc("SendMessageW")

	exe, err := os.Executable()
	if err != nil {
		return
	}
	iconPath := filepath.Join(filepath.Dir(exe), "app.ico")
	if _, err := os.Stat(iconPath); err != nil {
		return
	}
	iconPtr, err := windows.UTF16PtrFromString(iconPath)
	if err != nil {
		return
	}

	hwnd := findWindow(enumWindows, getPID, getText)
	if hwnd == 0 {
		return
	}

	hIcon, _, _ := loadImage.Call(0, uintptr(unsafe.Pointer(iconPtr)), imageIcon, 0, 0, lrLoadFile)
	if hIcon == 0 {
		return
	}
	sendMessage.Call(hwnd, wmSetIcon, iconBig, hIcon)
	sendMessage.Call(hwnd, wmSetIcon, iconSmall, hIcon)
}

// findWindow returns our process's visible top-level window with a title.
func findWindow(enumWindows, getPID, getText *windows.LazyProc) uintptr {
	pid := uint32(os.Getpid())
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var wpid uint32
		getPID.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
		if wpid != pid {
			return 1
		}
		var buf [512]uint16
		n, _, _ := getText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 {
			found = hwnd
			return 0 // stop enumeration
		}
		return 1
	})
	enumWindows.Call(cb, 0)
	return found
}

// startIconWatcher keeps trying for a few seconds until the window appears.
func startIconWatcher() {
	go func() {
		for i := 0; i < 40; i++ {
			applyWindowIcon()
			time.Sleep(250 * time.Millisecond)
		}
	}()
}
