package main

import (
	"embed"
	"io"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"gorm.io/gorm"

	"stzbHelper/global"
)

//go:embed all:frontend/dist
var assets embed.FS

var (
	// logWriter captures every log line so the UI can display them.
	logWriter = &global.LogWriter{}

	// db is the currently selected database (one .db file per game/account).
	db *gorm.DB

	// dbName is the stem of the selected database file.
	dbName string
)

func main() {
	// logs go to the in-app log page and to stzbHelper.log next to the exe
	log.SetOutput(io.MultiWriter(logWriter, openLogFile()))

	// Packet capture starts immediately and runs for the lifetime of the app.
	go runNpcap()

	app := &App{}
	err := wails.Run(&options.App{
		Title:            "StzbHelper",
		Width:            1600,
		Height:           900,
		Frameless:        true,
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 1},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnBeforeClose:    app.beforeClose,
		Bind:             []interface{}{app},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
