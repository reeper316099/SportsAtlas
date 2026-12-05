package stats

import (
	"strconv"
	"strings"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// Efficiency holds the numbers taken from official box scores, summed over finished games.
type Efficiency struct {
	ThirdDown     Ratio `json:"thirdDown"`
	FourthDown    Ratio `json:"fourthDown"`
	YardsPerPlay  Ratio `json:"yardsPerPlay"` // Made is total yards, Attempts is plays
	Takeaways     int   `json:"takeaways"`
	Giveaways     int   `json:"giveaways"`
	TurnoverGames int   `json:"turnoverGames"`
}

// TurnoverMargin is takeaways minus giveaways.
func (e Efficiency) TurnoverMargin() int { return e.Takeaways - e.Giveaways }

// BoxEfficiency reads the official box scores. A game missing a number is left out of that
// number only, and Ratio.Games says how many games counted.
func BoxEfficiency(season *model.Season) Efficiency {
	var out Efficiency
	for _, game := range finished(season) {
		us, them := sides(game, season.Team)
		box := game.TeamStats[us.Team]
		if made, attempts, ok := pair(box["thirdDownEff"]); ok {
			out.ThirdDown.add(made, attempts)
		}
		if made, attempts, ok := pair(box["fourthDownEff"]); ok {
			out.FourthDown.add(made, attempts)
		}
		yards, yardsOK := number(box["totalYards"])
		rushes, rushesOK := number(box["rushingAttempts"])
		_, passes, passesOK := pair(box["completionAttempts"])
		if yardsOK && rushesOK && passesOK {
			out.YardsPerPlay.add(yards, rushes+passes)
		}
		ours, oursOK := number(box["turnovers"])
		theirs, theirsOK := number(game.TeamStats[them.Team]["turnovers"])
		if oursOK && theirsOK {
			out.Giveaways += ours
			out.Takeaways += theirs
			out.TurnoverGames++
		}
	}
	return out
}

// number parses a box score value; false means it is not available.
func number(text string) (int, bool) {
	value, err := strconv.Atoi(text)
	return value, err == nil
}

// pair parses values such as "5-12".
func pair(text string) (made, attempts int, ok bool) {
	left, right, found := strings.Cut(text, "-")
	if !found {
		return 0, 0, false
	}
	made, madeOK := number(left)
	attempts, attemptsOK := number(right)
	if !madeOK || !attemptsOK || made < 0 || made > attempts {
		return 0, 0, false
	}
	return made, attempts, true
}

// Mismatch is a difference between the official box score and the sum of the plays.
type Mismatch struct {
	GameID int    `json:"gameId"`
	Team   string `json:"team"`
	Stat   string `json:"stat"`
	Box    int    `json:"box"`
	Plays  int    `json:"plays"`
}

// CrossCheck compares box score total yards with rush and pass play sums. Differences are
// reported, never "fixed".
func CrossCheck(season *model.Season) []Mismatch {
	var out []Mismatch
	for _, game := range finished(season) {
		for _, team := range []string{game.Home.Team, game.Away.Team} {
			box, ok := number(game.TeamStats[team]["totalYards"])
			if !ok {
				continue
			}
			sum := 0
			for i := range game.Plays {
				play := &game.Plays[i]
				if play.Offense == team && isScrimmage(play) && !play.Turnover && play.YardsGained != nil {
					sum += *play.YardsGained
				}
			}
			if sum != box {
				out = append(out, Mismatch{GameID: game.ID, Team: team, Stat: "totalYards", Box: box, Plays: sum})
			}
		}
	}
	return out
}
