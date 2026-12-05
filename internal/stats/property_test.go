//go:build !realdata

package stats

import (
	"math"
	"testing"

	"pgregory.net/rapid" // property tests: random inputs, rules that must always hold

	"github.com/reeper316099/SportsAtlas/internal/data"
	"github.com/reeper316099/SportsAtlas/internal/model"
)

// anyPlay draws a random play, sometimes with missing fields.
func anyPlay(t *rapid.T) model.Play {
	play := model.Play{
		ID: rapid.StringMatching(`[a-z]{6}`).Draw(t, "id"), DriveID: "d", Offense: "Us",
		Category: rapid.SampledFrom([]string{model.Run, model.Pass, model.Special, model.Penalty}).Draw(t, "cat"),
		Turnover: rapid.Bool().Draw(t, "turnover"),
	}
	if rapid.Bool().Draw(t, "hasYards") {
		yards := rapid.IntRange(-99, 99).Draw(t, "yards")
		play.YardsGained = &yards
	}
	return play
}

// TestCountsStayInRange checks counts are never negative and never exceed their sample.
func TestCountsStayInRange(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		points := 1
		season := &model.Season{Team: "Us", Games: []model.Game{{
			Status: model.Final, Home: model.Side{Team: "Us", Points: &points},
			Away:  model.Side{Team: "Them", Points: &points},
			Plays: rapid.SliceOf(rapid.Custom(anyPlay)).Draw(t, "plays"),
		}}}
		got := Explosive(season)
		if got.Made < 0 || got.Made > got.Attempts {
			t.Fatalf("explosive %+v", got)
		}
		if value, ok := got.Value(); ok && (value < 0 || value > 1) {
			t.Fatalf("share %v", value)
		}
		longest := LongestPlays(season, 5)
		for i := 1; i < len(longest); i++ {
			if *longest[i].Play.YardsGained > *longest[i-1].Play.YardsGained {
				t.Fatal("longest plays out of order")
			}
		}
	})
}

// TestBoxPairsNeverImpossible checks "made-attempts" text never yields more made than tried.
func TestBoxPairsNeverImpossible(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		made, attempts, ok := pair(rapid.String().Draw(t, "text"))
		if ok && (made < 0 || made > attempts) {
			t.Fatalf("pair gave %d of %d", made, attempts)
		}
	})
}

// TestDemoSeasonIsConsistent checks relations the made-up data is built to satisfy. Real data
// does not satisfy the drive-yard one, which is why the app shows official numbers.
func TestDemoSeasonIsConsistent(t *testing.T) {
	season, err := data.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, game := range finished(season) {
		sums := map[string]int{}
		for i := range game.Plays {
			play := &game.Plays[i]
			if (isScrimmage(play) || play.Category == model.Penalty) && play.YardsGained != nil {
				sums[play.DriveID] += *play.YardsGained
			}
		}
		for _, drive := range game.Drives {
			if drive.Yards != nil && sums[drive.ID] != *drive.Yards {
				t.Errorf("drive %s: plays add to %d, drive says %d", drive.ID, sums[drive.ID], *drive.Yards)
			}
		}
		for _, swing := range Swings(game, season.Team, 1000) {
			if math.Abs(swing.Change()) > 1 {
				t.Errorf("impossible swing %+v", swing)
			}
		}
	}
	for _, game := range finished(season) {
		if !DrivePointsReconcile(game) {
			t.Errorf("game %d: made-up drives should add up to the score", game.ID)
		}
	}
	record := SeasonRecord(season)
	if record.Games != 10 || record.Wins != 9 || record.Losses != 1 {
		t.Errorf("demo record %+v, want 9-1", record)
	}
	// The generator adds 3 yards to one box score, so the cross-check must notice something.
	if len(CrossCheck(season)) == 0 {
		t.Error("cross check found no differences")
	}
}
