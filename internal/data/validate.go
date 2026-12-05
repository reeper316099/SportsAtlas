package data

import (
	"errors"
	"fmt"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// checker collects every problem, so one run shows them all.
type checker struct{ problems []error }

// fail records one problem.
func (c *checker) fail(format string, args ...any) {
	c.problems = append(c.problems, fmt.Errorf(format, args...))
}

// within checks an optional number; a missing value is allowed.
func (c *checker) within(where, name string, value *int, low, high int) {
	if value != nil && (*value < low || *value > high) {
		c.fail("%s: %s=%d outside %d..%d", where, name, *value, low, high)
	}
}

// Validate applies the same rules as pipeline/validate.py.
func Validate(season *model.Season) error {
	c := &checker{}
	if season.SchemaVersion != schemaVersion {
		c.fail("unsupported schemaVersion %d", season.SchemaVersion)
	}
	if season.Demo != (season.Team == demoTeam) {
		c.fail("the demo flag must be set exactly for the made-up team")
	}
	if season.RefreshedAt == "" {
		c.fail("refreshedAt is missing")
	}
	if len(season.Games) == 0 {
		c.fail("no games")
	}
	seen := map[int]bool{}
	for i := range season.Games {
		game := &season.Games[i]
		if seen[game.ID] {
			c.fail("game %d: duplicate id", game.ID)
		}
		seen[game.ID] = true
		c.game(game, season.Team)
	}
	// errors.Join combines many errors into one, or returns nil when there are none.
	return errors.Join(c.problems...)
}

// game checks one game and everything inside it.
func (c *checker) game(game *model.Game, team string) {
	where := fmt.Sprintf("game %d", game.ID)
	switch game.Status {
	case model.Final:
		c.final(where, "home", game.Home)
		c.final(where, "away", game.Away)
	case model.Scheduled, model.Cancelled:
		if len(game.Plays) > 0 {
			c.fail("%s: a %s game cannot have plays", where, game.Status)
		}
	case model.InProgress:
	default:
		c.fail("%s: unknown status %q", where, game.Status)
	}
	if (game.Home.Team == team) == (game.Away.Team == team) {
		c.fail("%s: %s must be exactly one of the two sides", where, team)
	}

	drives := map[string]bool{}
	for i := range game.Drives {
		drives[game.Drives[i].ID] = true
	}
	plays := map[string]bool{}
	for i := range game.Plays {
		play := &game.Plays[i]
		here := where + " play " + play.ID
		if plays[play.ID] {
			c.fail("%s: duplicate id", here)
		}
		plays[play.ID] = true
		if !drives[play.DriveID] {
			c.fail("%s: unknown drive", here)
		}
		home, away := game.Home.Team, game.Away.Team
		if (play.Offense != home || play.Defense != away) && (play.Offense != away || play.Defense != home) {
			c.fail("%s: teams do not match the game", here)
		}
		c.within(here, "period", &play.Period, 1, 20)
		c.within(here, "clockSeconds", play.ClockSeconds, 0, 900)
		c.within(here, "down", play.Down, 1, 4)
		c.within(here, "distance", play.Distance, 0, 100)
		c.within(here, "yardLine", play.YardLine, 0, 100)
		c.within(here, "yardsToGoal", play.YardsToGoal, 0, 100)
		c.within(here, "yardsGained", play.YardsGained, -100, 100)
		c.within(here, "homeScore", &play.HomeScore, 0, 250)
		c.within(here, "awayScore", &play.AwayScore, 0, 250)
	}
	for _, point := range game.WinProbability {
		if point.Home == nil || *point.Home < 0 || *point.Home > 1 {
			c.fail("%s: win probability outside 0..1", where)
			break
		}
	}
}

// final requires a score that matches the quarter scores.
func (c *checker) final(where, label string, side model.Side) {
	if side.Points == nil || *side.Points < 0 {
		c.fail("%s: final game without a valid %s score", where, label)
		return
	}
	if side.LineScores == nil {
		return
	}
	sum := 0
	for _, points := range side.LineScores {
		sum += points
	}
	if sum != *side.Points {
		c.fail("%s: %s quarter scores do not add up to the final", where, label)
	}
}
