// Command SportsAtlas is the desktop app entry point.
package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/reeper316099/SportsAtlas/internal/appinfo"
	"github.com/reeper316099/SportsAtlas/internal/prefs"
)

// The go:embed directive below compiles the built frontend into the binary.
// The frontend must be built first, or compilation fails.
//
//go:embed all:frontend/dist
var assets embed.FS

// main starts the window and exposes App to the frontend.
func main() {
	app, err := NewApp()
	if err != nil {
		log.Fatal(err)
	}
	path, err := prefs.Path(appinfo.AppName)
	if err != nil {
		log.Fatal(err)
	}
	size := prefs.Load(path)
	err = wails.Run(&options.App{
		Title:       appinfo.AppName,
		Width:       size.Width,
		Height:      size.Height,
		MinWidth:    prefs.MinWidth,
		MinHeight:   prefs.MinHeight,
		AssetServer: &assetserver.Options{Assets: assets},
		Bind:        []any{app},
		OnStartup:   app.startup,
		// Without a Mac section Wails greys out the green button, which blocks full screen.
		Mac: &mac.Options{},
		OnBeforeClose: func(ctx context.Context) bool {
			return saveWindow(ctx, path)
		},
	})
	if err != nil {
		log.Fatalf("run app: %v", err)
	}
}
