package main

import "testing"

// TestBindings calls every frontend-facing method once against the built-in content.
func TestBindings(t *testing.T) {
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	guides := app.Guides()
	if len(guides) == 0 || guides[0].Diagram == "" || len(guides[0].Terms) == 0 {
		t.Fatal("guide payload is incomplete")
	}
	if len(app.Schedule().Games) == 0 {
		t.Fatal("schedule is empty")
	}
	if game, err := app.Game(app.Schedule().Games[0].ID); err != nil || len(game.Plays) == 0 {
		t.Fatalf("game: %v", err)
	}
	if _, err := app.Game(-1); err == nil {
		t.Fatal("unknown game accepted")
	}
	if len(app.Highlights()) == 0 || len(app.Players()) == 0 {
		t.Fatal("highlights or players are empty")
	}
	if guides[0].Sport.ID != "football" {
		t.Fatal("football must come first")
	}
	for _, payload := range guides {
		if page, err := app.cheatSheet(payload.Sport.ID); err != nil || len(page) == 0 {
			t.Fatalf("cheat sheet for %s: %v", payload.Sport.ID, err)
		}
	}
	if _, err := app.cheatSheet("../x"); err == nil {
		t.Fatal("unknown sport exported")
	}
	if len(app.Search("down")) == 0 || app.Search("zzzz") == nil {
		t.Fatal("search must find terms and never return null")
	}
	skipped := make([]int, len(guides[0].Sport.Quiz))
	for i := range skipped {
		skipped[i] = -1
	}
	if got, err := app.Grade(guides[0].Sport.ID, skipped); err != nil || got.Score != 0 {
		t.Fatalf("grade = %+v, %v", got, err)
	}
	if _, err := app.Grade("curling", nil); err == nil {
		t.Fatal("unknown sport accepted")
	}
}
