package views

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/reeper316099/SportsAtlas/internal/model"
	"github.com/reeper316099/SportsAtlas/internal/stats"
)

const notAvailable = "not available"

// Card is one number on the highlights board, with how it was worked out.
type Card struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Value   string   `json:"value"`
	Sample  string   `json:"sample"`
	Meaning string   `json:"meaning"`
	Steps   []string `json:"steps"`
	Plays   []Moment `json:"plays"`
}

// Moment links a card to one play in the game viewer.
type Moment struct {
	Label  string `json:"label"`
	GameID int    `json:"gameId"`
	PlayID string `json:"playId"`
}

// played is one finished game with a label such as "vs Sample Tech".
type played struct {
	label string
	game  *model.Game
	only  *model.Season // a season holding just this game, so season functions work per game
}

// finishedGames lists final games with both scores, in date order.
func finishedGames(season *model.Season) []played {
	var out []played
	for _, result := range stats.Results(season) {
		i := slices.IndexFunc(season.Games, func(g model.Game) bool { return g.ID == result.GameID })
		row := newRow(season.Team, &season.Games[i])
		prefix := "vs "
		if row.Site == "away" {
			prefix = "at "
		}
		out = append(out, played{
			label: prefix + row.Opponent, game: &season.Games[i],
			only: &model.Season{Team: season.Team, Games: []model.Game{season.Games[i]}},
		})
	}
	return out
}

// games words a count of games.
func games(n int) string {
	if n == 1 {
		return "1 game"
	}
	return fmt.Sprintf("%d games", n)
}

// percent formats a made-of-attempts number with both counts.
func percent(r stats.Ratio) (value, sample string) {
	share, ok := r.Value()
	if !ok {
		return notAvailable, "no attempts in the data"
	}
	return fmt.Sprintf("%.0f%%", share*100), fmt.Sprintf("%d of %d, %s", r.Made, r.Attempts, games(r.Games))
}

// perUnit formats a total divided by a count.
func perUnit(r stats.Ratio, made, unit string) (value, sample string) {
	each, ok := r.Value()
	if !ok {
		return notAvailable, "nothing to divide by"
	}
	return fmt.Sprintf("%.1f", each), fmt.Sprintf("%d %s over %d %s, %s", r.Made, made, r.Attempts, unit, games(r.Games))
}

// units names the two numbers of a ratio, such as "yards" and "plays".
type units struct{ made, of string }

// ratioCard builds a card from a season statistic, listing each game's share in the steps.
func ratioCard(
	season *model.Season, list []played, card Card,
	stat func(*model.Season) stats.Ratio, format func(stats.Ratio) (string, string), unit units,
) Card {
	card.Value, card.Sample = format(stat(season))
	for _, p := range list {
		one := stat(p.only)
		if one.Games == 0 {
			card.Steps = append(card.Steps, p.label+": "+notAvailable+", left out")
			continue
		}
		card.Steps = append(card.Steps, fmt.Sprintf("%s: %d %s / %d %s", p.label, one.Made, unit.made, one.Attempts, unit.of))
	}
	total := stat(season)
	card.Steps = append(card.Steps, fmt.Sprintf("Season: %d %s / %d %s = %s",
		total.Made, unit.made, total.Attempts, unit.of, card.Value))
	return card
}

// recordCards covers the record and scoring.
func recordCards(season *model.Season, list []played) []Card {
	record := stats.SeasonRecord(season)
	if record.Games == 0 {
		return nil
	}
	text := fmt.Sprintf("%d–%d", record.Wins, record.Losses)
	if record.Ties > 0 {
		text += fmt.Sprintf("–%d", record.Ties)
	}
	var results, scored, allowed []string
	for _, r := range stats.Results(season) {
		results = append(results, fmt.Sprintf("%s %d–%d against %s", r.Letter, r.For, r.Against, r.Opponent))
		scored = append(scored, fmt.Sprintf("%d against %s", r.For, r.Opponent))
		allowed = append(allowed, fmt.Sprintf("%d by %s", r.Against, r.Opponent))
	}
	n := float64(record.Games)
	margin := float64(record.PointsFor-record.PointsAgainst) / n
	sample := games(len(list))
	return []Card{
		{
			ID: "record", Title: "Record", Value: text, Sample: sample,
			Meaning: fmt.Sprintf("Average margin %+.1f points per game.", margin),
			Steps: append(results, fmt.Sprintf("Margin: (%d − %d) / %d = %+.1f",
				record.PointsFor, record.PointsAgainst, record.Games, margin)),
		},
		{
			ID: "offense", Title: "Points scored per game", Sample: sample,
			Value:   fmt.Sprintf("%.1f", float64(record.PointsFor)/n),
			Meaning: "Higher means the team scores more.",
			Steps:   append(scored, fmt.Sprintf("%d points / %d games", record.PointsFor, record.Games)),
		},
		{
			ID: "defense", Title: "Points allowed per game", Sample: sample,
			Value:   fmt.Sprintf("%.1f", float64(record.PointsAgainst)/n),
			Meaning: "Lower means the defense gives up less.",
			Steps:   append(allowed, fmt.Sprintf("%d points / %d games", record.PointsAgainst, record.Games)),
		},
	}
}

// efficiencyCards covers conversions, yards, turnovers and scoring chances.
func efficiencyCards(season *model.Season, list []played) []Card {
	box := func(pick func(stats.Efficiency) stats.Ratio) func(*model.Season) stats.Ratio {
		return func(s *model.Season) stats.Ratio { return pick(stats.BoxEfficiency(s)) }
	}
	plain := func(r stats.Ratio) (string, string) { return perUnit(r, "yards", "plays") }
	drives := func(r stats.Ratio) (string, string) { return perUnit(r, "points", "drives") }
	out := []Card{
		ratioCard(season, list, Card{ID: "yards", Title: "Yards per play",
			Meaning: "Ground gained on an average run or pass, from official box scores."},
			box(func(e stats.Efficiency) stats.Ratio { return e.YardsPerPlay }), plain, units{"yards", "plays"}),
		ratioCard(season, list, Card{ID: "third", Title: "Third-down conversions",
			Meaning: "How often third down became a new set of downs."},
			box(func(e stats.Efficiency) stats.Ratio { return e.ThirdDown }), percent, units{"converted", "tries"}),
		ratioCard(season, list, Card{ID: "fourth", Title: "Fourth-down conversions",
			Meaning: "How often going for it on fourth down worked."},
			box(func(e stats.Efficiency) stats.Ratio { return e.FourthDown }), percent, units{"converted", "tries"}),
		ratioCard(season, list, Card{ID: "redzone", Title: "Red-zone touchdowns",
			Meaning: fmt.Sprintf("Share of drives with a down inside the %d that ended in a touchdown.", stats.RedZoneYards)},
			stats.RedZoneTouchdowns, percent, units{"touchdowns", "red-zone drives"}),
		ratioCard(season, list, Card{ID: "ppd", Title: "Points per drive",
			Meaning: "Final score divided by offensive drives. Includes defense and special teams points."},
			stats.PointsPerDrive, drives, units{"points", "drives"}),
	}

	total := stats.BoxEfficiency(season)
	margin := Card{ID: "turnovers", Title: "Turnover margin", Value: notAvailable,
		Sample: games(total.TurnoverGames), Meaning: "Takeaways minus giveaways. Positive is good."}
	if total.TurnoverGames > 0 {
		margin.Value = fmt.Sprintf("%+d", total.TurnoverMargin())
		for _, p := range list {
			one := stats.BoxEfficiency(p.only)
			if one.TurnoverGames == 1 {
				margin.Steps = append(margin.Steps,
					fmt.Sprintf("%s: took %d, gave %d", p.label, one.Takeaways, one.Giveaways))
			}
		}
		margin.Steps = append(margin.Steps, fmt.Sprintf("%d takeaways − %d giveaways", total.Takeaways, total.Giveaways))
	}

	explosive := stats.Explosive(season)
	big := Card{ID: "explosive", Title: "Explosive plays", Value: notAvailable, Sample: "no plays in the data",
		Meaning: fmt.Sprintf("Runs of %d+ yards or passes of %d+ yards, no turnover.",
			stats.ExplosiveRunYards, stats.ExplosivePassYards)}
	if explosive.Games > 0 {
		big.Value = strconv.Itoa(explosive.Made)
		big.Sample = fmt.Sprintf("%.1f per game; %d of %d plays, %s",
			float64(explosive.Made)/float64(explosive.Games), explosive.Made, explosive.Attempts, games(explosive.Games))
		for _, p := range list {
			if one := stats.Explosive(p.only); one.Games == 1 {
				big.Steps = append(big.Steps, fmt.Sprintf("%s: %d of %d plays", p.label, one.Made, one.Attempts))
			}
		}
	}

	fourth := stats.FourthQuarter(season)
	late := Card{ID: "late", Title: "Fourth-quarter scoring", Value: notAvailable, Sample: games(fourth.Games),
		Meaning: "Points for and against in the fourth quarter, overtime not included."}
	if fourth.Games > 0 {
		late.Value = fmt.Sprintf("%d–%d", fourth.Made, fourth.Attempts)
		for _, p := range list {
			if one := stats.FourthQuarter(p.only); one.Games == 1 {
				late.Steps = append(late.Steps, fmt.Sprintf("%s: %d–%d", p.label, one.Made, one.Attempts))
			}
		}
	}
	return append(out, margin, big, late)
}

// momentCards covers the longest plays, biggest swings and biggest comeback.
func momentCards(season *model.Season, list []played) []Card {
	label := map[int]string{}
	for _, p := range list {
		label[p.game.ID] = p.label
	}
	var out []Card

	if longest := stats.LongestPlays(season, 5); len(longest) > 0 {
		card := Card{ID: "longest", Title: "Longest plays", Value: fmt.Sprintf("%d yds", *longest[0].Play.YardsGained),
			Sample: "top five runs and passes", Meaning: "The biggest single gains of the season.",
			Steps: []string{"Every run and pass without a turnover, sorted by yards gained."}}
		for _, ref := range longest {
			what := "Description not available"
			if ref.Play.Text != nil {
				what = *ref.Play.Text
			}
			card.Plays = append(card.Plays, Moment{
				Label:  fmt.Sprintf("%d yds %s: %s", *ref.Play.YardsGained, label[ref.GameID], what),
				GameID: ref.GameID, PlayID: ref.Play.ID,
			})
		}
		out = append(out, card)
	}

	var swings []stats.Swing
	withModel := 0
	for _, p := range list {
		game := stats.Swings(p.game, season.Team, 5)
		if len(game) > 0 {
			withModel++
		}
		swings = append(swings, game...)
	}
	if len(swings) > 0 {
		slices.SortFunc(swings, func(a, b stats.Swing) int {
			return cmp.Or(cmp.Compare(math.Abs(b.Change()), math.Abs(a.Change())), cmp.Compare(a.PlayID, b.PlayID))
		})
		swings = swings[:min(5, len(swings))]
		card := Card{ID: "swings", Title: "Biggest momentum swings",
			Value:   fmt.Sprintf("%+.0f%% win chance", swings[0].Change()*100),
			Sample:  games(withModel) + " with a model",
			Meaning: "Largest changes in the data provider's win probability model. An estimate, not a fact.",
			Steps:   []string{"The change between neighbouring entries in each game's model feed, largest first."}}
		for _, swing := range swings {
			card.Plays = append(card.Plays, Moment{
				Label:  fmt.Sprintf("%s: %.0f%% to %.0f%%", label[swing.GameID], swing.Before*100, swing.After*100),
				GameID: swing.GameID, PlayID: swing.PlayID,
			})
		}
		out = append(out, card)
	}

	if comeback, ok := stats.BiggestComeback(season); ok {
		out = append(out, Card{ID: "comeback", Title: "Biggest comeback win",
			Value: fmt.Sprintf("%d points", comeback.Deficit), Sample: label[comeback.GameID],
			Meaning: "Largest deficit at a quarter break in a game the team won.",
			Steps: []string{fmt.Sprintf("Behind by %d after quarter %d, then won.", comeback.Deficit, comeback.Quarter),
				"Uses quarter scores, so a deficit erased within a quarter is not counted."}})
	}
	return out
}

// leaderStats are the season totals used to name a leader in each area.
var leaderStats = []struct{ category, statType, title string }{
	{"passing", "YDS", "Passing yards leader"},
	{"rushing", "YDS", "Rushing yards leader"},
	{"receiving", "YDS", "Receiving yards leader"},
	{"defensive", "TOT", "Tackles leader"},
}

// leaderCards names the top player per area from the season totals.
func leaderCards(season *model.Season) []Card {
	var out []Card
	for _, want := range leaderStats {
		type entry struct {
			name  string
			value float64
		}
		var entries []entry
		for _, stat := range season.PlayerStats {
			if stat.Category != want.category || stat.StatType != want.statType {
				continue
			}
			if value, err := strconv.ParseFloat(stat.Value, 64); err == nil {
				entries = append(entries, entry{stat.Name, value})
			}
		}
		if len(entries) == 0 {
			continue
		}
		slices.SortFunc(entries, func(a, b entry) int {
			return cmp.Or(cmp.Compare(b.value, a.value), cmp.Compare(a.name, b.name))
		})
		card := Card{ID: want.category, Title: want.title, Value: entries[0].name,
			Sample:  fmt.Sprintf("%g, season total", entries[0].value),
			Meaning: "From the provider's season totals for this team only."}
		for _, e := range entries[:min(5, len(entries))] {
			card.Steps = append(card.Steps, fmt.Sprintf("%s: %g", e.name, e.value))
		}
		out = append(out, card)
	}
	return out
}

// NewHighlights builds the board. It compares the team with nobody.
func NewHighlights(season *model.Season) []Card {
	list := finishedGames(season)
	out := []Card{}
	if len(list) > 0 {
		out = append(out, recordCards(season, list)...)
		out = append(out, efficiencyCards(season, list)...)
		out = append(out, momentCards(season, list)...)
	}
	return append(out, leaderCards(season)...)
}
