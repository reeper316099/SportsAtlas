// Package stats computes season and game numbers from the dataset. Every function is pure:
// same input, same output. Definitions are written out in docs/DATA_FORMAT.md.
package stats

import (
	"slices"
	"strconv"
	"strings"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// Explosive play thresholds, shown in the app next to every explosive-play number.
const (
	ExplosiveRunYards  = 10
	ExplosivePassYards = 20
	RedZoneYards       = 20
)

// Ratio is a "made out of attempts" number that keeps its sample size.
type Ratio struct {
	Made     int `json:"made"`
	Attempts int `json:"attempts"`
	Games    int `json:"games"` // games that had the numbers needed
}

// Value divides, and reports false when there is nothing to divide by.
func (r Ratio) Value() (float64, bool) {
	if r.Attempts == 0 {
		return 0, false
	}
	return float64(r.Made) / float64(r.Attempts), true
}

// add accumulates one game's numbers.
func (r *Ratio) add(made, attempts int) {
	r.Made += made
	r.Attempts += attempts
	r.Games++
}

// Record is wins and losses with points.
type Record struct {
	Wins             int    `json:"wins"`
	Losses           int    `json:"losses"`
	Ties             int    `json:"ties"`
	ConferenceWins   int    `json:"conferenceeWins"`
	ConferenceLosses int    `json:"conferenceeLosses"`
	PointsFor        int    `json:"pointsFor"`
	PointsAgainst    int    `json:"pointsAgainst"`
	Games            int    `json:"games"`
	Streak           string `json:"streak"` // such as "W3"; empty before the first game
}

// Result is one finished game from the team's point of view.
type Result struct {
	GameID     int    `json:"gameId"`
	Opponent   string `json:"opponent"`
	For        int    `json:"for"`
	Against    int    `json:"against"`
	Letter     string `json:"letter"` // W, L or T
	Overtime   bool   `json:"overtime"`
	conference bool
}

// Results lists finished games in the order played.
func Results(season *model.Season) []Result {
	games := finished(season)
	out := make([]Result, 0, len(games))
	for _, game := range games {
		us, them := sides(game, season.Team)
		letter := "T"
		if *us.Points > *them.Points {
			letter = "W"
		} else if *us.Points < *them.Points {
			letter = "L"
		}
		out = append(out, Result{
			GameID: game.ID, Opponent: them.Team, For: *us.Points, Against: *them.Points,
			Letter: letter, Overtime: len(us.LineScores) > 4, conference: game.ConferenceGame,
		})
	}
	return out
}

// SeasonRecord totals the finished games.
func SeasonRecord(season *model.Season) Record {
	var record Record
	run, last := 0, ""
	for _, result := range Results(season) {
		record.Games++
		record.PointsFor += result.For
		record.PointsAgainst += result.Against
		switch result.Letter {
		case "W":
			record.Wins++
			if result.conference {
				record.ConferenceWins++
			}
		case "L":
			record.Losses++
			if result.conference {
				record.ConferenceLosses++
			}
		default:
			record.Ties++
		}
		if result.Letter != last {
			run, last = 0, result.Letter
		}
		run++
		record.Streak = last + strconv.Itoa(run)
	}
	return record
}

// finished returns final games sorted by date, without changing the season.
func finished(season *model.Season) []*model.Game {
	var out []*model.Game
	for i := range season.Games {
		game := &season.Games[i]
		if game.Status == model.Final && game.Home.Points != nil && game.Away.Points != nil {
			out = append(out, game)
		}
	}
	slices.SortStableFunc(out, func(a, b *model.Game) int { return strings.Compare(a.Date, b.Date) })
	return out
}

// sides splits a game into the team and its opponent.
func sides(game *model.Game, team string) (us, them model.Side) {
	if game.Home.Team == team {
		return game.Home, game.Away
	}
	return game.Away, game.Home
}
