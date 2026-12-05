// Command SportsAtlas is the desktop app entry point.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/reeper316099/SportsAtlas/internal/appinfo"
)

// The go:embed directive below compiles the built frontend into the binary.
// The frontend must be built first, or compilation fails.
//
//go:embed all:frontend/dist
var assets embed.FS

// main starts the window and exposes App to the frontend.
func main() {
	err := wails.Run(&options.App{
		Title:       appinfo.AppName,
		Width:       1280,
		Height:      800,
		MinWidth:    1100,
		MinHeight:   720,
		AssetServer: &assetserver.Options{Assets: assets},
		Bind:        []any{&App{}},
	})
	if err != nil {
		log.Fatalf("run app: %v", err)
	}
}
