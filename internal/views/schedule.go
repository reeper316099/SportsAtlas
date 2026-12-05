// Package views turns the raw season into the small shapes each screen needs.
package views

import (
	"github.com/reeper316099/SportsAtlas/internal/model"
	"github.com/reeper316099/SportsAtlas/internal/stats"
)

// Schedule is everything the schedule screen draws.
type Schedule struct {
	Demo        bool   `json:"demo"`
	Team        string `json:"team"`
	Year        int    `json:"season"`
	RefreshedAt string `json:"refreshedAt"`
	Wins        int    `json:"wins"`
	Losses      int    `json:"losses"`
	Ties        int    `json:"ties"`
	Games       []Row  `json:"games"`
	// Totals covers finished games: conference record, points and streak.
	Totals stats.Record `json:"totals"`
}

// Row is one game seen from our team's side. A nil pointer means "not available".
type Row struct {
	ID             int          `json:"id"`
	Week           int          `json:"week"`
	SeasonType     string       `json:"seasonType"`
	Date           string       `json:"date"`
	Site           string       `json:"site"` // home, away or neutral
	Opponent       string       `json:"opponent"`
	Venue          *string      `json:"venue"`
	ConferenceGame bool         `json:"conferenceGame"`
	Status         model.Status `json:"status"`
	TeamPoints     *int         `json:"teamPoints"`
	OpponentPoints *int         `json:"opponentPoints"`
	Result         string       `json:"result"` // W, L, T, or empty when unknown
}

// NewSchedule builds the schedule; only final games with both scores count in the record.
func NewSchedule(season *model.Season) Schedule {
	out := Schedule{
		Demo: season.Demo, Team: season.Team, Year: season.Year,
		RefreshedAt: season.RefreshedAt, Games: []Row{}, Totals: stats.SeasonRecord(season),
	}
	for i := range season.Games {
		row := newRow(season.Team, &season.Games[i])
		switch row.Result {
		case "W":
			out.Wins++
		case "L":
			out.Losses++
		case "T":
			out.Ties++
		}
		out.Games = append(out.Games, row)
	}
	return out
}

// newRow describes one game from the team's side.
func newRow(team string, game *model.Game) Row {
	us, them, site := game.Home, game.Away, "home"
	if game.Away.Team == team {
		us, them, site = game.Away, game.Home, "away"
	}
	if game.NeutralSite {
		site = "neutral"
	}
	row := Row{
		ID: game.ID, Week: game.Week, SeasonType: game.SeasonType, Date: game.Date,
		Site: site, Opponent: them.Team, Venue: game.Venue, ConferenceGame: game.ConferenceGame,
		Status: game.Status, TeamPoints: us.Points, OpponentPoints: them.Points,
	}
	if game.Status == model.Final && us.Points != nil && them.Points != nil {
		switch {
		case *us.Points > *them.Points:
			row.Result = "W"
		case *us.Points < *them.Points:
			row.Result = "L"
		default:
			row.Result = "T"
		}
	}
	return row
}
