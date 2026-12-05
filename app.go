package main

import "github.com/reeper316099/SportsAtlas/internal/appinfo"

// App is the object whose exported methods the frontend can call (Wails "binding").
type App struct{}

// Info is what the frontend needs to draw the shell.
type Info struct {
	Name       string `json:"name"`
	Disclaimer string `json:"disclaimer"`
}

// Info returns the app name and disclaimer so the frontend never hard-codes them.
func (a *App) Info() Info {
	return Info{Name: appinfo.AppName, Disclaimer: appinfo.Disclaimer}
}
