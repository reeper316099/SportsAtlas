package stats

import (
	"cmp"
	"math"
	"slices"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// isScrimmage is true for plays the data labels as a run or a pass (sacks count as passes).
func isScrimmage(play *model.Play) bool {
	return play.Category == model.Run || play.Category == model.Pass
}

// IsExplosive applies the definition: a run of 10+ yards or a pass of 20+ yards, no turnover.
func IsExplosive(play *model.Play) bool {
	if play.Turnover || play.YardsGained == nil {
		return false
	}
	switch play.Category {
	case model.Run:
		return *play.YardsGained >= ExplosiveRunYards
	case model.Pass:
		return *play.YardsGained >= ExplosivePassYards
	}
	return false
}

// Explosive counts the team's explosive plays; Made is the count, Attempts is run and pass plays.
func Explosive(season *model.Season) Ratio {
	var out Ratio
	for _, game := range finished(season) {
		if len(game.Plays) == 0 {
			continue
		}
		made, attempts := 0, 0
		for i := range game.Plays {
			play := &game.Plays[i]
			if play.Offense != season.Team || !isScrimmage(play) {
				continue
			}
			attempts++
			if IsExplosive(play) {
				made++
			}
		}
		out.add(made, attempts)
	}
	return out
}

// PointsPerDrive divides the team's final score by its drives on offense; Made is points,
// Attempts is drives. The score includes defensive and special teams points, and the app must
// say so. Drive-level points are not used because the real feed's running scores are unreliable.
func PointsPerDrive(season *model.Season) Ratio {
	var out Ratio
	for _, game := range finished(season) {
		drives := 0
		for i := range game.Drives {
			if game.Drives[i].Offense == season.Team {
				drives++
			}
		}
		if drives > 0 {
			us, _ := sides(game, season.Team)
			out.add(*us.Points, drives)
		}
	}
	return out
}

// DrivePointsReconcile reports whether the points on every drive add up to both final scores.
// When they do not, the app shows drive points for that game as "not available".
func DrivePointsReconcile(game *model.Game) bool {
	if game.Home.Points == nil || game.Away.Points == nil || len(game.Drives) == 0 {
		return false
	}
	totals := map[string]int{}
	for i := range game.Drives {
		drive := &game.Drives[i]
		totals[drive.Offense] += drive.Points
		totals[drive.Defense] += drive.OpponentPoints
	}
	return totals[game.Home.Team] == *game.Home.Points && totals[game.Away.Team] == *game.Away.Points
}

// RedZoneTouchdowns counts drives with a down played at the opponent's 20 or closer (Attempts)
// and how many of those ended in a touchdown (Made).
func RedZoneTouchdowns(season *model.Season) Ratio {
	var out Ratio
	for _, game := range finished(season) {
		if len(game.Plays) == 0 {
			continue
		}
		inside := map[string]bool{}
		for i := range game.Plays {
			play := &game.Plays[i]
			if play.Offense == season.Team && play.Down != nil && play.YardsToGoal != nil &&
				*play.YardsToGoal <= RedZoneYards {
				inside[play.DriveID] = true
			}
		}
		made := 0
		for i := range game.Drives {
			if inside[game.Drives[i].ID] && game.Drives[i].Outcome == "touchdown" {
				made++
			}
		}
		out.add(made, len(inside))
	}
	return out
}

// FourthQuarter totals fourth-quarter points; Made is for, Attempts is against.
func FourthQuarter(season *model.Season) Ratio {
	var out Ratio
	for _, game := range finished(season) {
		us, them := sides(game, season.Team)
		if len(us.LineScores) >= 4 && len(them.LineScores) >= 4 {
			out.add(us.LineScores[3], them.LineScores[3])
		}
	}
	return out
}

// PlayRef points at one play in one game.
type PlayRef struct {
	GameID int        `json:"gameId"`
	Play   model.Play `json:"play"`
}

// LongestPlays returns the team's longest run and pass plays, ties broken by play id.
func LongestPlays(season *model.Season, limit int) []PlayRef {
	var out []PlayRef
	for _, game := range finished(season) {
		for i := range game.Plays {
			play := &game.Plays[i]
			if play.Offense == season.Team && isScrimmage(play) && !play.Turnover && play.YardsGained != nil {
				out = append(out, PlayRef{GameID: game.ID, Play: *play})
			}
		}
	}
	slices.SortFunc(out, func(a, b PlayRef) int {
		return cmp.Or(cmp.Compare(*b.Play.YardsGained, *a.Play.YardsGained), cmp.Compare(a.Play.ID, b.Play.ID))
	})
	return out[:min(max(limit, 0), len(out))]
}

// Swing is a change in the provider's win probability model, from the team's point of view.
type Swing struct {
	GameID int     `json:"gameId"`
	PlayID string  `json:"playId"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

// Change is positive when the estimate moved in the team's favour.
func (s Swing) Change() float64 { return s.After - s.Before }

// Swings ranks the largest changes between neighbouring entries of the model's feed. The change
// is attributed to the later entry; the feed does not say exactly when it was measured.
func Swings(game *model.Game, team string, limit int) []Swing {
	var out []Swing
	previous, have := 0.0, false
	for _, point := range game.WinProbability {
		if point.Home == nil {
			have = false // never bridge a gap
			continue
		}
		chance := *point.Home
		if game.Home.Team != team {
			chance = 1 - chance
		}
		if have {
			out = append(out, Swing{GameID: game.ID, PlayID: point.PlayID, Before: previous, After: chance})
		}
		previous, have = chance, true
	}
	slices.SortFunc(out, func(a, b Swing) int {
		return cmp.Or(cmp.Compare(math.Abs(b.Change()), math.Abs(a.Change())), cmp.Compare(a.PlayID, b.PlayID))
	})
	return out[:min(max(limit, 0), len(out))]
}

// Comeback is a win in which the team trailed at the end of a quarter.
type Comeback struct {
	GameID  int `json:"gameId"`
	Deficit int `json:"deficit"`
	Quarter int `json:"quarter"`
}

// BiggestComeback uses official quarter scores, so a deficit erased within a quarter is not
// counted. It reports false when no win involved trailing at a quarter break.
func BiggestComeback(season *model.Season) (Comeback, bool) {
	var best Comeback
	for _, game := range finished(season) {
		us, them := sides(game, season.Team)
		if *us.Points <= *them.Points || len(us.LineScores) != len(them.LineScores) {
			continue
		}
		ours, theirs := 0, 0
		for quarter := range us.LineScores {
			ours += us.LineScores[quarter]
			theirs += them.LineScores[quarter]
			if theirs-ours > best.Deficit {
				best = Comeback{GameID: game.ID, Deficit: theirs - ours, Quarter: quarter + 1}
			}
		}
	}
	return best, best.Deficit > 0
}

// OrderProblems counts places where the clock or score moves backwards, which the real feed
// does now and then. The app reports it instead of reordering plays by guesswork.
func OrderProblems(game *model.Game) int {
	problems := 0
	for i := 1; i < len(game.Plays); i++ {
		a, b := &game.Plays[i-1], &game.Plays[i]
		clockUp := a.Period == b.Period && a.ClockSeconds != nil && b.ClockSeconds != nil &&
			*b.ClockSeconds > *a.ClockSeconds
		if clockUp || b.Period < a.Period || b.HomeScore < a.HomeScore || b.AwayScore < a.AwayScore {
			problems++
		}
	}
	return problems
}
