package views

import (
	"maps"
	"slices"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// Player is one of the team's players with whatever numbers the data has.
type Player struct {
	Name     string       `json:"name"`
	Jersey   *int         `json:"jersey"`
	Position *string      `json:"position"`
	Season   []StatLine   `json:"season"`
	Games    []PlayerGame `json:"games"`
}

// StatLine is one number exactly as the provider gave it.
type StatLine struct {
	Category string `json:"category"`
	StatType string `json:"statType"`
	Value    string `json:"value"`
}

// PlayerGame is a player's box score lines from one game.
type PlayerGame struct {
	GameID   int        `json:"gameId"`
	Opponent string     `json:"opponent"`
	Lines    []StatLine `json:"lines"`
}

// NewPlayers lists everyone with at least one number, sorted by name. Season totals carry no
// player id, so entries are matched by name.
func NewPlayers(season *model.Season) []Player {
	byName := map[string]*Player{}
	get := func(name string) *Player {
		if byName[name] == nil {
			byName[name] = &Player{Name: name, Season: []StatLine{}, Games: []PlayerGame{}}
		}
		return byName[name]
	}
	for _, stat := range season.PlayerStats {
		player := get(stat.Name)
		player.Season = append(player.Season, StatLine{stat.Category, stat.StatType, stat.Value})
	}
	for i := range season.Games {
		game := &season.Games[i]
		row := newRow(season.Team, game)
		for _, stat := range game.PlayerStats {
			if stat.Team != season.Team {
				continue
			}
			player := get(stat.Name)
			last := len(player.Games) - 1
			if last < 0 || player.Games[last].GameID != game.ID {
				player.Games = append(player.Games, PlayerGame{GameID: game.ID, Opponent: row.Opponent})
				last++
			}
			player.Games[last].Lines = append(player.Games[last].Lines,
				StatLine{stat.Category, stat.StatType, stat.Value})
		}
	}
	for _, entry := range season.Roster {
		if player := byName[entry.Name]; player != nil {
			player.Jersey, player.Position = entry.Jersey, entry.Position
		}
	}
	out := []Player{}
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, *byName[name])
	}
	return out
}
