package main

import (
	"fmt"
	"sort"
)

const season = 2099 // far in the future so nobody mistakes it for real data

// spec describes one scheduled game and the edge case it exists to cover.
type spec struct {
	week                             int
	opponent                         string
	atHome, neutral, conference      bool
	cancelled, unplayed, lose, extra bool
	noWinProbability                 bool
}

// schedule lists the fake season: week 6 is a bye and the last game is a bowl not yet played.
func schedule() []spec {
	return []spec{
		{week: 1, opponent: "Sample Tech", atHome: true},
		{week: 2, opponent: "Placeholder A&M", neutral: true},
		{week: 3, opponent: "Mock Valley", atHome: true, conference: true},
		{week: 4, opponent: "Fixture College", conference: true, lose: true},
		{week: 5, opponent: "Dummy State", atHome: true, conference: true, extra: true},
		{week: 7, opponent: "Test Polytechnic", conference: true},
		{week: 8, opponent: "Stub City", atHome: true, conference: true, noWinProbability: true},
		{week: 9, opponent: "Lorem University", conference: true},
		{week: 10, opponent: "Ipsum State", atHome: true, conference: true},
		{week: 11, opponent: "Faux Mountain", conference: true, cancelled: true},
		{week: 12, opponent: "Pretend Poly", atHome: true, conference: true},
		{week: 1, opponent: "Imaginary U", neutral: true, unplayed: true},
	}
}

// players returns the invented names used for a team.
func players(name string) map[string][]string {
	if name == team {
		return map[string][]string{
			"QB": {"Avery Demo"},
			"RB": {"Blake Sample", "Casey Mock"},
			"WR": {"Devon Fixture", "Ellis Stub", "Finley Test"},
			"K":  {"Gray Placeholder"},
		}
	}
	return map[string][]string{
		"QB": {name + " QB"}, "RB": {name + " RB"}, "WR": {name + " WR"}, "K": {name + " K"},
	}
}

// play runs a whole game, retrying with new seeds until it has the shape the spec asks for.
func play(index, gameID int, sp spec, home, away string) *sim {
	for attempt := range 5000 {
		s := newSim(uint64(index*10000+attempt), gameID, home, away) //nolint:gosec // small positive numbers
		first, second := home, away
		s.half(first)
		s.endPeriod(second, 75)
		s.half(second)
		tied := s.score[home] == s.score[away]
		if sp.extra != tied {
			continue
		}
		if sp.extra {
			s.overtime()
		}
		won := s.score[team] > s.score[s.other(team)]
		if won == sp.lose {
			continue
		}
		s.record(home, "End of Game", "End of game", 0, 0, 50, 0, false)
		return s
	}
	panic(fmt.Sprintf("no seed produced the requested game %d", gameID))
}

// half alternates possessions until the second or fourth quarter runs out.
func (s *sim) half(receiver string) {
	offense, start := receiver, 75
	last := s.period + 1
	for s.period < last || s.clock > 0 {
		next := s.drive(offense, start)
		offense, start = s.other(offense), next
	}
}

// overtime gives each team a possession from the 25 until one leads.
func (s *sim) overtime() {
	for s.score[s.home] == s.score[s.away] {
		s.period++
		s.clock = 0
		for name := range s.line {
			s.line[name] = append(s.line[name], 0)
		}
		s.drive(s.away, 25)
		s.drive(s.home, 25)
	}
}

// generate builds every fake response, keyed by the file name the pipeline expects.
func generate() map[string]any {
	files := map[string]any{}
	var games, drives, teamStats, playerStats, rankings []obj
	var cancelled []int
	for i, sp := range schedule() {
		id := 900001 + i
		home, away := sp.opponent, team
		if sp.atHome || sp.neutral {
			home, away = team, sp.opponent
		}
		seasonType := "regular"
		month, day := 9+(sp.week-1)/4, 1+((sp.week-1)%4)*7
		date := fmt.Sprintf("%d-%02d-%02dT19:00:00.000Z", season, month, day)
		if sp.unplayed {
			seasonType, date = "postseason", fmt.Sprintf("%d-12-30T19:00:00.000Z", season)
		}
		game := obj{
			"id": id, "season": season, "week": sp.week, "seasonType": seasonType, "startDate": date,
			"completed": !sp.cancelled && !sp.unplayed, "neutralSite": sp.neutral,
			"conferenceGame": sp.conference, "venue": home + " Field",
			"homeTeam": home, "awayTeam": away, "homeConference": "Example Conference",
			"awayConference": "Example Conference",
			"homePoints":     nil, "awayPoints": nil, "homeLineScores": nil, "awayLineScores": nil,
		}
		games = append(games, game)
		if sp.cancelled {
			cancelled = append(cancelled, id)
		}
		if sp.cancelled || sp.unplayed {
			continue
		}

		s := play(i+1, id, sp, home, away)
		if i == 2 {
			s.drives[len(s.drives)/2]["driveResult"] = "Uncategorized"
		}
		game["homePoints"], game["awayPoints"] = s.score[home], s.score[away]
		game["homeLineScores"], game["awayLineScores"] = s.line[home], s.line[away]
		files[fmt.Sprintf("plays_%s_w%02d", seasonType, sp.week)] = s.plays
		if !sp.noWinProbability {
			files[fmt.Sprintf("wp_%d", id)] = s.wp
		}
		drives = append(drives, s.drives...)

		var sides []obj
		for _, name := range []string{home, away} {
			// Real box scores do not always equal the play sums; copy that in one game.
			extraYards := 0
			if i == 4 && name == team {
				extraYards = 3
			}
			sides = append(sides, obj{"team": name, "points": s.score[name], "stats": s.box[name].stats(extraYards)})
		}
		teamStats = append(teamStats, obj{"id": id, "teams": sides})
		playerStats = append(playerStats, obj{"id": id, "teams": []obj{s.playerBox(home), s.playerBox(away)}})
		rankings = append(rankings, obj{
			"season": season, "seasonType": seasonType, "week": sp.week,
			"polls": []obj{{"poll": "AP Top 25", "ranks": []obj{{"rank": max(5, 20-i), "school": team}}}},
		})
	}

	files["games"] = games
	files["drives"] = drives
	files["games_teams"] = teamStats
	files["games_players"] = playerStats
	files["rankings"] = rankings
	files["roster"] = roster()
	files["stats_player_season"] = seasonStats(playerStats)
	files["overrides"] = obj{"team": team, "cancelledGameIds": cancelled}
	return files
}

// stats formats totals the way the API does: every value is a string.
func (b *boxScore) stats(extraYards int) []obj {
	values := []struct{ category, stat string }{
		{"totalYards", fmt.Sprint(b.rushYds + b.passYds + extraYards)},
		{"rushingYards", fmt.Sprint(b.rushYds + extraYards)},
		{"rushingAttempts", fmt.Sprint(b.rushAtt)},
		{"netPassingYards", fmt.Sprint(b.passYds)},
		{"completionAttempts", fmt.Sprintf("%d-%d", b.passCmp, b.passAtt)},
		{"thirdDownEff", fmt.Sprintf("%d-%d", b.thirdMade, b.third)},
		{"fourthDownEff", fmt.Sprintf("%d-%d", b.fourthMade, b.fourth)},
		{"turnovers", fmt.Sprint(b.turnovers)},
		{"totalPenaltiesYards", fmt.Sprintf("%d-%d", b.penalties, b.penaltyYds)},
		{"firstDowns", fmt.Sprint(b.firstDowns)},
		{"possessionTime", fmt.Sprintf("%d:%02d", b.possession/60, b.possession%60)},
	}
	out := make([]obj, 0, len(values))
	for _, v := range values {
		out = append(out, obj{"category": v.category, "stat": v.stat})
	}
	return out
}

// playerBox gives one team's passing and scoring leaders for a game.
func (s *sim) playerBox(name string) obj {
	b := s.box[name]
	leader := func(role string, value int) []obj {
		return []obj{{"id": "p-" + role, "name": players(name)[role][0], "stat": fmt.Sprint(value)}}
	}
	return obj{"team": name, "categories": []obj{
		{"name": "passing", "types": []obj{
			{"name": "YDS", "athletes": leader("QB", b.passYds)},
			{"name": "TD", "athletes": leader("QB", b.passTD)},
		}},
		{"name": "kicking", "types": []obj{{"name": "FG", "athletes": leader("K", b.fieldGoals)}}},
	}}
}

// roster lists the invented players of the fake team.
func roster() []obj {
	var out []obj
	positions := []string{"K", "QB", "RB", "WR"}
	number := 1
	for _, position := range positions {
		for _, full := range players(team)[position] {
			var first, last string
			if _, err := fmt.Sscan(full, &first, &last); err != nil {
				panic(err)
			}
			out = append(out, obj{
				"id": fmt.Sprintf("p-%d", number), "firstName": first, "lastName": last, "team": team,
				"jersey": number, "year": 1 + number%4, "position": position,
				// Present in the real feed; the pipeline must drop it.
				"homeCity": "Nowhere",
			})
			number++
		}
	}
	return out
}

// seasonStats totals the fake team's per-game player numbers.
func seasonStats(games []obj) []obj {
	type key struct{ player, category, statType string }
	totals := map[key]int{}
	for _, game := range games {
		for _, side := range game["teams"].([]obj) {
			if side["team"] != team {
				continue
			}
			for _, category := range side["categories"].([]obj) {
				for _, kind := range category["types"].([]obj) {
					for _, athlete := range kind["athletes"].([]obj) {
						var value int
						if _, err := fmt.Sscan(athlete["stat"].(string), &value); err != nil {
							panic(err)
						}
						totals[key{athlete["name"].(string), category["name"].(string), kind["name"].(string)}] += value
					}
				}
			}
		}
	}
	keys := make([]key, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
	out := make([]obj, 0, len(keys))
	for _, k := range keys {
		out = append(out, obj{"season": season, "team": team, "player": k.player,
			"category": k.category, "statType": k.statType, "stat": fmt.Sprint(totals[k])})
	}
	return out
}
