package views

import (
	"slices"
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// TestHighlights checks hand-countable numbers and that missing data stays missing.
func TestHighlights(t *testing.T) {
	n := func(v int) *int { return &v }
	season := &model.Season{Team: "Us",
		Games: []model.Game{
			{ID: 1, Date: "1", Status: model.Final, Home: model.Side{Team: "Us", Points: n(30)},
				Away:      model.Side{Team: "A", Points: n(10)},
				TeamStats: map[string]map[string]string{"Us": {"thirdDownEff": "3-4"}}},
			{ID: 2, Date: "2", Status: model.Final, Home: model.Side{Team: "B", Points: n(21)},
				Away: model.Side{Team: "Us", Points: n(14)}},
		},
		PlayerStats: []model.SeasonStat{
			{Name: "Low", Category: "rushing", StatType: "YDS", Value: "9"},
			{Name: "High", Category: "rushing", StatType: "YDS", Value: "100"},
		},
	}
	cards := NewHighlights(season)
	card := func(id string) Card {
		i := slices.IndexFunc(cards, func(c Card) bool { return c.ID == id })
		if i < 0 {
			t.Fatalf("no card %q", id)
		}
		return cards[i]
	}
	for id, want := range map[string]string{
		"record": "1–1", "offense": "22.0", "defense": "15.5", "third": "75%",
		"fourth": "not available", "turnovers": "not available", "rushing": "High",
	} {
		if got := card(id).Value; got != want {
			t.Errorf("%s = %q, want %q", id, got, want)
		}
	}
	if got := card("third").Sample; got != "3 of 4, 1 game" {
		t.Errorf("sample = %q", got)
	}
	if got := card("third").Steps; !slices.Contains(got, "at B: not available, left out") {
		t.Errorf("steps do not say a game was left out: %v", got)
	}
	if len(NewHighlights(&model.Season{Team: "Us"})) != 0 {
		t.Error("an empty season must give no cards")
	}
}

// TestPlayers checks names are merged and opponents are left out.
func TestPlayers(t *testing.T) {
	jersey := 7
	got := NewPlayers(&model.Season{Team: "Us",
		Roster:      []model.Player{{Name: "P", Jersey: &jersey}, {Name: "NoStats"}},
		PlayerStats: []model.SeasonStat{{Name: "P", Category: "rushing", StatType: "YDS", Value: "5"}},
		Games: []model.Game{{ID: 1, Home: model.Side{Team: "Us"}, Away: model.Side{Team: "A"},
			PlayerStats: []model.GameStat{
				{Team: "Us", Name: "P", Category: "rushing", StatType: "YDS", Value: "5"},
				{Team: "Us", Name: "P", Category: "rushing", StatType: "CAR", Value: "2"},
				{Team: "A", Name: "Q"},
			}}},
	})
	if len(got) != 1 || got[0].Jersey == nil || len(got[0].Games) != 1 || len(got[0].Games[0].Lines) != 2 {
		t.Fatalf("got %+v", got)
	}
}

// TestPollFor checks that a missing poll, an unlisted team and a ranked team stay distinct.
func TestPollFor(t *testing.T) {
	rank := 7
	season := &model.Season{Team: "Us", Rankings: []model.Ranking{
		{SeasonType: "regular", Week: 2, Poll: rankingPoll, School: "Them", Rank: &rank},
	}}
	if pollFor(season, &Row{Week: 1, SeasonType: "regular", Opponent: "Them"}) != nil {
		t.Fatal("a week without a poll should give nil")
	}
	got := pollFor(season, &Row{Week: 2, SeasonType: "regular", Opponent: "Them"})
	if got == nil || got.Team != nil || got.Opponent == nil || *got.Opponent != 7 {
		t.Fatalf("unexpected poll: %+v", got)
	}
}
