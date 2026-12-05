package main

import (
	"fmt"
	"maps"
	"slices"
)

// statKinds lists, in output order, the player numbers the fake box score reports.
var statKinds = []struct {
	category string
	types    []string
}{
	{"passing", []string{"YDS", "TD", "INT"}},
	{"rushing", []string{"CAR", "YDS", "TD"}},
	{"receiving", []string{"REC", "YDS", "TD"}},
	{"defensive", []string{"TOT"}},
	{"kicking", []string{"FG"}},
}

// statKey names one number of one player.
type statKey struct{ team, category, statType, name string }

// count adds to a player's number for this game.
func (s *sim) count(team, name, category, statType string, amount int) {
	if s.tally == nil {
		s.tally = map[statKey]int{}
	}
	s.tally[statKey{team, category, statType, name}] += amount
}

// credit records who did what on a run or pass. The tackler is picked from the play number,
// not the random generator, so adding player stats does not change any game.
func (s *sim) credit(offense, kind string, gained int, touchdown bool) {
	scored := 0
	if touchdown {
		scored = 1
	}
	switch kind {
	case "Rush", "Sack":
		runner := s.rusher
		if kind == "Sack" {
			runner = s.passer // college rules count a sack as a run by the passer
		}
		s.count(offense, runner, "rushing", "CAR", 1)
		s.count(offense, runner, "rushing", "YDS", gained)
		s.count(offense, runner, "rushing", "TD", scored)
	case "Pass Reception":
		s.count(offense, s.passer, "passing", "YDS", gained)
		s.count(offense, s.passer, "passing", "TD", scored)
		s.count(offense, s.receiver, "receiving", "REC", 1)
		s.count(offense, s.receiver, "receiving", "YDS", gained)
		s.count(offense, s.receiver, "receiving", "TD", scored)
	case "Interception":
		s.count(offense, s.passer, "passing", "INT", 1)
		return
	default:
		return
	}
	if !touchdown {
		defense := s.other(offense)
		role := []string{"LB", "DB"}[len(s.plays)%2]
		pool := players(defense)[role]
		s.count(defense, pool[len(s.plays)/2%len(pool)], "defensive", "TOT", 1)
	}
}

// playerID gives the fake team's players their roster ids; opponents get a name-based id.
func playerID(name string) string {
	for i, player := range roster() {
		if fmt.Sprintf("%s %s", player["firstName"], player["lastName"]) == name {
			return fmt.Sprintf("p-%d", i+1)
		}
	}
	return "p-" + name
}

// playerBox formats one team's player numbers the way the API nests them.
func (s *sim) playerBox(team string) obj {
	var categories []obj
	for _, kind := range statKinds {
		var types []obj
		for _, statType := range kind.types {
			values := map[string]int{}
			for key, value := range s.tally {
				if key.team == team && key.category == kind.category && key.statType == statType {
					values[key.name] = value
				}
			}
			if len(values) == 0 {
				continue
			}
			var athletes []obj
			for _, name := range slices.Sorted(maps.Keys(values)) {
				athletes = append(athletes, obj{"id": playerID(name), "name": name, "stat": fmt.Sprint(values[name])})
			}
			types = append(types, obj{"name": statType, "athletes": athletes})
		}
		if len(types) > 0 {
			categories = append(categories, obj{"name": kind.category, "types": types})
		}
	}
	return obj{"team": team, "categories": categories}
}
