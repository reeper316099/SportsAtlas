package stats

import (
	"reflect"
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// n returns a pointer to a number, for optional fields.
func n(v int) *int { return &v }

// f returns a pointer to a decimal.
func f(v float64) *float64 { return &v }

// snap builds one scrimmage play for team "Us".
func snap(id, category string, gained, toGoal int) model.Play {
	return model.Play{
		ID: id, DriveID: "d1", Offense: "Us", Defense: "Them", Category: category,
		Down: n(1), Distance: n(10), YardsGained: n(gained), YardsToGoal: n(toGoal),
	}
}

// season is small enough to total by hand: a 24-21 win after trailing, then a 10-17 loss.
func season() *model.Season {
	interception := snap("p5", model.Pass, 30, 50)
	interception.Turnover = true
	return &model.Season{Team: "Us", Games: []model.Game{
		{
			ID: 2, Date: "2099-09-08", Status: model.Final,
			Home: model.Side{Team: "Them", Points: n(17), LineScores: []int{7, 3, 7, 0}},
			Away: model.Side{Team: "Us", Points: n(10), LineScores: []int{0, 3, 0, 7}},
			TeamStats: map[string]map[string]string{
				"Us":   {"thirdDownEff": "1-4", "turnovers": "2"},
				"Them": {"turnovers": "0"},
			},
		},
		{
			ID: 1, Date: "2099-09-01", Status: model.Final, ConferenceGame: true,
			Home: model.Side{Team: "Us", Points: n(24), LineScores: []int{0, 7, 7, 10}},
			Away: model.Side{Team: "Them", Points: n(21), LineScores: []int{14, 0, 7, 0}},
			TeamStats: map[string]map[string]string{
				"Us": {
					"thirdDownEff": "5-8", "fourthDownEff": "1-1", "totalYards": "300",
					"rushingAttempts": "30", "completionAttempts": "20-30", "turnovers": "1",
				},
				"Them": {"turnovers": "3"},
			},
			Plays: []model.Play{
				snap("p1", model.Run, 10, 75),  // explosive run
				snap("p2", model.Run, 9, 65),   // one yard short of explosive
				snap("p3", model.Pass, 20, 56), // explosive pass
				snap("p4", model.Pass, 19, 20), // red zone trip, not explosive
				interception,                   // long, but a turnover
			},
			Drives: []model.Drive{
				{ID: "d1", Offense: "Us", Outcome: "touchdown", Points: 7},
				{ID: "d2", Offense: "Us", Outcome: "punt"},
				{ID: "d3", Offense: "Them", Outcome: "touchdown", Points: 7},
			},
		},
		{ID: 3, Date: "2099-09-15", Status: model.Scheduled, Home: model.Side{Team: "Us"}},
	}}
}

// TestHandCheckedNumbers compares each statistic with totals worked out from season() above.
func TestHandCheckedNumbers(t *testing.T) {
	s := season()
	record := SeasonRecord(s)
	want := Record{Wins: 1, Losses: 1, ConferenceWins: 1, PointsFor: 34, PointsAgainst: 38, Games: 2, Streak: "L1"}
	if record != want {
		t.Errorf("record = %+v, want %+v", record, want)
	}
	box := BoxEfficiency(s)
	checks := []struct {
		name      string
		got, want Ratio
	}{
		{"third down", box.ThirdDown, Ratio{Made: 6, Attempts: 12, Games: 2}},
		{"fourth down", box.FourthDown, Ratio{Made: 1, Attempts: 1, Games: 1}},
		{"yards per play", box.YardsPerPlay, Ratio{Made: 300, Attempts: 60, Games: 1}},
		{"explosive", Explosive(s), Ratio{Made: 2, Attempts: 5, Games: 1}},
		// 24 final points over 2 drives on offense; the other final game has no drives listed.
		{"points per drive", PointsPerDrive(s), Ratio{Made: 24, Attempts: 2, Games: 1}},
		{"red zone", RedZoneTouchdowns(s), Ratio{Made: 1, Attempts: 1, Games: 1}},
		{"fourth quarter", FourthQuarter(s), Ratio{Made: 17, Attempts: 0, Games: 2}},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %+v, want %+v", c.name, c.got, c.want)
		}
	}
	if box.TurnoverMargin() != 0 || box.Takeaways != 3 || box.Giveaways != 3 {
		t.Errorf("turnovers = %+v", box)
	}
	if got, ok := BiggestComeback(s); !ok || got != (Comeback{GameID: 1, Deficit: 14, Quarter: 1}) {
		t.Errorf("comeback = %+v %v", got, ok)
	}
	longest := LongestPlays(s, 2)
	if len(longest) != 2 || longest[0].Play.ID != "p3" || longest[1].Play.ID != "p4" {
		t.Errorf("longest = %+v", longest)
	}
	// Play sum without the turnover is 10+9+20+19 = 58, against a box score of 300.
	mismatches := CrossCheck(s)
	if !reflect.DeepEqual(mismatches, []Mismatch{{GameID: 1, Team: "Us", Stat: "totalYards", Box: 300, Plays: 58}}) {
		t.Errorf("cross check = %+v", mismatches)
	}
}

// TestSwings checks ranking, the team's point of view and that gaps are not bridged.
func TestSwings(t *testing.T) {
	game := &model.Game{ID: 1, Home: model.Side{Team: "Them"}, WinProbability: []model.WinPoint{
		{PlayID: "a", Home: f(0.5)}, {PlayID: "b", Home: f(0.75)}, {PlayID: "c", Home: f(0.25)},
		{PlayID: "gap"}, {PlayID: "d", Home: f(1)},
	}}
	got := Swings(game, "Us", 10)
	if len(got) != 2 || got[0].PlayID != "c" || got[0].Change() != 0.5 || got[1].Change() != -0.25 {
		t.Errorf("swings = %+v", got)
	}
}

// TestEmptySeason checks "nothing to divide by" is reported rather than shown as zero percent.
func TestEmptySeason(t *testing.T) {
	empty := &model.Season{Team: "Us"}
	if _, ok := BoxEfficiency(empty).ThirdDown.Value(); ok {
		t.Error("empty season produced a percentage")
	}
	if _, ok := BiggestComeback(empty); ok {
		t.Error("empty season produced a comeback")
	}
	if len(LongestPlays(empty, 5))+len(Results(empty)) != 0 {
		t.Error("empty season produced rows")
	}
}

// TestOrderProblems counts a clock that goes up and a score that goes down.
func TestOrderProblems(t *testing.T) {
	game := &model.Game{Plays: []model.Play{
		{Period: 1, ClockSeconds: n(100), HomeScore: 7},
		{Period: 1, ClockSeconds: n(200), HomeScore: 7},
		{Period: 1, ClockSeconds: n(50), HomeScore: 0},
	}}
	if got := OrderProblems(game); got != 2 {
		t.Errorf("OrderProblems = %d, want 2", got)
	}
}

// TestDrivePointsReconcile accepts drives that add up to both finals and rejects ones that do not.
func TestDrivePointsReconcile(t *testing.T) {
	game := &model.Game{
		Home: model.Side{Team: "Us", Points: n(7)}, Away: model.Side{Team: "Them", Points: n(2)},
		Drives: []model.Drive{{Offense: "Us", Defense: "Them", Points: 7, OpponentPoints: 2}},
	}
	if !DrivePointsReconcile(game) {
		t.Error("matching drives rejected")
	}
	game.Drives[0].Points = 6
	if DrivePointsReconcile(game) {
		t.Error("short total accepted")
	}
	game.Drives = nil
	if DrivePointsReconcile(game) {
		t.Error("game without drives accepted")
	}
}
