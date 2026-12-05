package views

import (
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// TestNewSchedule checks sides, results, and that missing scores stay missing.
func TestNewSchedule(t *testing.T) {
	n := func(v int) *int { return &v }
	side := func(team string, points *int) model.Side { return model.Side{Team: team, Points: points} }
	got := NewSchedule(&model.Season{Team: "Us", Games: []model.Game{
		{Status: model.Final, Home: side("Us", n(20)), Away: side("A", n(10))},
		{Status: model.Final, Home: side("B", n(20)), Away: side("Us", n(10))},
		{Status: model.Final, NeutralSite: true, Home: side("Us", n(7)), Away: side("C", n(7))},
		{Status: model.Final, Home: side("Us", nil), Away: side("D", n(3))},
		{Status: model.Scheduled, Home: side("Us", nil), Away: side("E", nil)},
	}})
	if got.Wins != 1 || got.Losses != 1 || got.Ties != 1 {
		t.Fatalf("record = %d-%d-%d", got.Wins, got.Losses, got.Ties)
	}
	want := []struct{ site, opponent, result string }{
		{"home", "A", "W"}, {"away", "B", "L"}, {"neutral", "C", "T"}, {"home", "D", ""}, {"home", "E", ""},
	}
	for i, w := range want {
		row := got.Games[i]
		if row.Site != w.site || row.Opponent != w.opponent || row.Result != w.result {
			t.Errorf("game %d = %s %s %q, want %+v", i, row.Site, row.Opponent, row.Result, w)
		}
	}
	if got.Games[3].TeamPoints != nil {
		t.Error("a missing score became a number")
	}
}
