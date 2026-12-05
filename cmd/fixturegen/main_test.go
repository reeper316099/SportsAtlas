package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCommittedFixturesAreCurrent proves generation is deterministic and the repo copy matches it.
func TestCommittedFixturesAreCurrent(t *testing.T) {
	dir := t.TempDir()
	if err := write(dir); err != nil {
		t.Fatal(err)
	}
	fresh, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	committed, err := filepath.Glob("../../fixtures/synthetic/api/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(fresh) != len(committed) {
		t.Fatalf("generated %d files, repo has %d: run go run ./cmd/fixturegen", len(fresh), len(committed))
	}
	for _, path := range fresh {
		want, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join("../../fixtures/synthetic/api", filepath.Base(path)))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, got) {
			t.Errorf("%s is out of date: run go run ./cmd/fixturegen", filepath.Base(path))
		}
	}
}

// TestSeasonCoversEdgeCases checks the situations later code must handle really exist.
func TestSeasonCoversEdgeCases(t *testing.T) {
	files := generate()
	games := files["games"].([]obj)
	var overtime, losses, unfinished, neutral int
	for _, g := range games {
		if g["completed"] != true {
			unfinished++
			continue
		}
		home, away := g["homePoints"].(int), g["awayPoints"].(int)
		if home == away {
			t.Errorf("game %v ended tied", g["id"])
		}
		if (g["homeTeam"] == team) != (home > away) {
			losses++
		}
		if len(g["homeLineScores"].([]int)) > 4 {
			overtime++
		}
		if g["neutralSite"] == true {
			neutral++
		}
		sum := 0
		for _, q := range g["homeLineScores"].([]int) {
			sum += q
		}
		if sum != home {
			t.Errorf("game %v quarter scores add to %d, final is %d", g["id"], sum, home)
		}
	}
	if overtime != 1 || losses != 1 || unfinished != 2 || neutral != 1 {
		t.Errorf("overtime=%d losses=%d unfinished=%d neutral=%d, want 1, 1, 2, 1", overtime, losses, unfinished, neutral)
	}
}

// TestPlayTextMatchesYards catches descriptions that disagree with the recorded yards.
func TestPlayTextMatchesYards(t *testing.T) {
	for name, content := range generate() {
		plays, ok := content.([]obj)
		if !ok || !strings.HasPrefix(name, "plays_") {
			continue
		}
		for _, p := range plays {
			text, _ := p["playText"].(string)
			if strings.Contains(text, " yds") && !strings.Contains(text, "punt") && !strings.Contains(text, "FG") &&
				!strings.Contains(text, fmt.Sprintf("for %d yds", p["yardsGained"])) {
				t.Errorf("%s: %q records %v yards", name, text, p["yardsGained"])
			}
		}
	}
}
