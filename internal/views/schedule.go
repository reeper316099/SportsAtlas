// Package views turns the raw season into the small shapes each screen needs.
package views

import "github.com/reeper316099/SportsAtlas/internal/model"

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
		RefreshedAt: season.RefreshedAt, Games: []Row{},
	}
	for _, game := range season.Games {
		us, them, site := game.Home, game.Away, "home"
		if game.Away.Team == season.Team {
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
				out.Wins++
			case *us.Points < *them.Points:
				row.Result = "L"
				out.Losses++
			default:
				row.Result = "T"
				out.Ties++
			}
		}
		out.Games = append(out.Games, row)
	}
	return out
}
