package views

import (
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// TestNewGame checks the away team's win chance is flipped and gaps stay empty.
func TestNewGame(t *testing.T) {
	chance := 0.75
	season := &model.Season{Team: "Us", Games: []model.Game{{
		ID: 7, Home: model.Side{Team: "Them"}, Away: model.Side{Team: "Us"},
		Plays:          []model.Play{{ID: "a"}, {ID: "b"}},
		WinProbability: []model.WinPoint{{PlayID: "a", Home: &chance}, {PlayID: "b"}},
	}}}
	if _, ok := NewGame(season, 8); ok {
		t.Fatal("found a game that does not exist")
	}
	got, ok := NewGame(season, 7)
	if !ok || len(got.Plays) != 2 {
		t.Fatalf("got %+v", got)
	}
	if got.Record != (Record{}) {
		t.Errorf("a game with no result changed the record: %+v", got.Record)
	}
	if got.Plays[0].WinChance == nil || *got.Plays[0].WinChance != 0.25 {
		t.Errorf("away chance = %v, want 0.25", got.Plays[0].WinChance)
	}
	if got.Plays[1].WinChance != nil {
		t.Error("a missing estimate became a number")
	}
}
