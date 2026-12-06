package views

import (
	"slices"

	"github.com/reeper316099/SportsAtlas/internal/explain"
	"github.com/reeper316099/SportsAtlas/internal/model"
	"github.com/reeper316099/SportsAtlas/internal/stats"
)

// swingCount is how many of the largest win probability changes are listed.
const swingCount = 5

// Game is everything the game viewer draws.
type Game struct {
	Team          string                       `json:"team"`
	Summary       Row                          `json:"summary"`
	Home          model.Side                   `json:"home"`
	Away          model.Side                   `json:"away"`
	Record        Record                       `json:"record"` // the team's record through this game
	Plays         []PlayView                   `json:"plays"`
	Drives        []model.Drive                `json:"drives"`
	DrivePointsOK bool                         `json:"drivePointsOk"`
	TeamStats     map[string]map[string]string `json:"teamStats"`
	PlayerStats   []model.GameStat             `json:"playerStats"`
	Swings        []stats.Swing                `json:"swings"`
	Mismatches    []stats.Mismatch             `json:"mismatches"`
	OrderProblems int                          `json:"orderProblems"`
}

// Record counts wins, losses and ties.
type Record struct {
	Wins   int `json:"wins"`
	Losses int `json:"losses"`
	Ties   int `json:"ties"`
}

// recordThrough counts the team's results up to and including games[last].
func recordThrough(season *model.Season, last int) Record {
	var out Record
	for i := range season.Games[:last+1] {
		switch newRow(season.Team, &season.Games[i]).Result {
		case "W":
			out.Wins++
		case "L":
			out.Losses++
		case "T":
			out.Ties++
		}
	}
	return out
}

// PlayView is a play plus what the app works out about it.
type PlayView struct {
	model.Play                     // embedded: its fields appear directly in the JSON
	Explanation []explain.Sentence `json:"explanation"`
	Explosive   bool               `json:"explosive"`
	// WinChance is the provider's model estimate for our team, from 0 to 1.
	WinChance *float64 `json:"winChance"`
	// Players are our players named in the play text.
	Players []Mention `json:"players"`
}

// NewGame builds the viewer data for one game; false means there is no such game.
func NewGame(season *model.Season, id int) (Game, bool) {
	index := slices.IndexFunc(season.Games, func(g model.Game) bool { return g.ID == id })
	if index < 0 {
		return Game{}, false
	}
	game := &season.Games[index]
	out := Game{
		Team: season.Team, Summary: newRow(season.Team, game), Home: game.Home, Away: game.Away,
		Record: recordThrough(season, index),
		Plays:  []PlayView{}, Drives: game.Drives, DrivePointsOK: stats.DrivePointsReconcile(game),
		TeamStats: game.TeamStats, PlayerStats: game.PlayerStats,
		Swings: stats.Swings(game, season.Team, swingCount), OrderProblems: stats.OrderProblems(game),
	}
	for _, mismatch := range stats.CrossCheck(season) {
		if mismatch.GameID == id {
			out.Mismatches = append(out.Mismatches, mismatch)
		}
	}
	chances := map[string]float64{}
	for _, point := range game.WinProbability {
		if point.Home == nil {
			continue
		}
		chance := *point.Home
		if game.Home.Team != season.Team {
			chance = 1 - chance
		}
		chances[point.PlayID] = chance
	}
	names := newMatcher(season.Roster)
	for i := range game.Plays {
		play := &game.Plays[i]
		view := PlayView{
			Play: *play, Explanation: explain.Play(play), Explosive: stats.IsExplosive(play),
			Players: names.find(play.Text),
		}
		if chance, ok := chances[play.ID]; ok {
			view.WinChance = &chance
		}
		out.Plays = append(out.Plays, view)
	}
	return out, true
}
