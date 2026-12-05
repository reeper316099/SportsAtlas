//go:build !realdata

package data

import (
	"bytes"
	"compress/gzip"
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// demo loads a fresh copy of the embedded demo season.
func demo(t *testing.T) *model.Season {
	t.Helper()
	season, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded: %v", err)
	}
	return season
}

// TestDefaultBuildIsDemoOnly guards the rule that ordinary builds never contain real data.
func TestDefaultBuildIsDemoOnly(t *testing.T) {
	season := demo(t)
	if !season.Demo || season.Team != demoTeam {
		t.Fatalf("default build embedded demo=%t team=%q", season.Demo, season.Team)
	}
}

// TestValidateRejects mirrors the cases tested against pipeline/validate.py.
func TestValidateRejects(t *testing.T) {
	bad := 9
	cases := map[string]func(*model.Season){
		"down":        func(s *model.Season) { s.Games[0].Plays[0].Down = &bad },
		"drive":       func(s *model.Season) { s.Games[0].Plays[0].DriveID = "nope" },
		"team":        func(s *model.Season) { s.Games[0].Plays[0].Offense = "Somebody Else" },
		"score":       func(s *model.Season) { s.Games[0].Home.Points = &bad },
		"demo flag":   func(s *model.Season) { s.Demo = false },
		"duplicate":   func(s *model.Season) { s.Games[1].ID = s.Games[0].ID },
		"status":      func(s *model.Season) { s.Games[0].Status = "postponed" },
		"win chance":  func(s *model.Season) { s.Games[0].WinProbability[0].Home = nil },
		"no schedule": func(s *model.Season) { s.Games = nil },
	}
	for name, damage := range cases {
		season := demo(t)
		damage(season)
		if err := Validate(season); err == nil {
			t.Errorf("%s: Validate accepted a broken season", name)
		}
	}
}

// TestLoadRejectsBadFiles checks corrupt input and unknown fields fail loudly.
func TestLoadRejectsBadFiles(t *testing.T) {
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write([]byte(`{"schemaVersion":1,"surprise":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	for name, input := range map[string][]byte{"not gzip": []byte("hello"), "unknown field": packed.Bytes()} {
		if _, err := Load(input); err == nil {
			t.Errorf("%s: Load succeeded", name)
		}
	}
}
