//go:build realdata

package data

import "testing"

// TestRealBuildIsNotDemo checks a real-data build loads, validates and shows no demo banner.
// It runs only with -tags realdata on a machine that has the private dataset.
func TestRealBuildIsNotDemo(t *testing.T) {
	season, err := Embedded()
	if err != nil {
		t.Fatalf("Embedded: %v", err)
	}
	if season.Demo || season.Team == demoTeam {
		t.Fatalf("real build embedded demo=%t team=%q", season.Demo, season.Team)
	}
}
