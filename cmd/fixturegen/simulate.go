package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const (
	team       = "Example State"
	periodSecs = 900
)

// obj is a loose JSON object, handy for imitating API responses.
type obj = map[string]any

// sim holds the running state of one simulated game.
type sim struct {
	rng                   *rand.Rand
	gameID                int
	home, away            string
	score                 map[string]int
	line                  map[string][]int
	period, clock         int
	plays, drives, wp     []obj
	box                   map[string]*boxScore
	driveNumber, playedIn int
	tally                 map[statKey]int
	passer, rusher        string // who took part in the latest snap
	receiver              string
}

// boxScore accumulates one team's totals as plays happen.
type boxScore struct {
	rushAtt, rushYds, passAtt, passCmp, passYds  int
	third, thirdMade, fourth, fourthMade         int
	turnovers, penalties, penaltyYds, firstDowns int
	possession                                   int
}

// newSim prepares a game; the same seed always produces the same game.
func newSim(seed uint64, gameID int, home, away string) *sim {
	return &sim{
		// A fixed generator is the point here: fixtures must be reproducible, not secret.
		rng:    rand.New(rand.NewPCG(seed, 99)), //nolint:gosec
		gameID: gameID, home: home, away: away,
		score:  map[string]int{home: 0, away: 0},
		line:   map[string][]int{home: {0, 0, 0, 0}, away: {0, 0, 0, 0}},
		box:    map[string]*boxScore{home: {}, away: {}},
		period: 1, clock: periodSecs,
	}
}

// between returns a random whole number from low to high inclusive.
func (s *sim) between(low, high int) int { return low + s.rng.IntN(high-low+1) }

// other returns the opposing team.
func (s *sim) other(name string) string {
	if name == s.home {
		return s.away
	}
	return s.home
}

// addPoints credits a score to the team and the current quarter.
func (s *sim) addPoints(name string, points int) {
	s.score[name] += points
	s.line[name][s.period-1] += points
}

// spot converts "yards to the opponent goal" to the yard line measured from the home goal.
func (s *sim) spot(offense string, toGoal int) int {
	if offense == s.home {
		return 100 - toGoal
	}
	return toGoal
}

// record appends one play, with the score as it stands after the play.
func (s *sim) record(offense, playType, text string, down, distance, toGoal, gained int, scoring bool) {
	s.playedIn++
	id := fmt.Sprintf("%d%04d", s.gameID, len(s.plays)+1)
	defense := s.other(offense)
	var ppa any // stays null for non-scrimmage plays and, now and then, at random
	if down > 0 && s.rng.IntN(12) != 0 {
		ppa = math.Round(float64(gained-3)*90) / 1000
	}
	s.plays = append(s.plays, obj{
		"gameId": s.gameID, "driveId": s.driveID(), "id": id,
		"driveNumber": s.driveNumber, "playNumber": s.playedIn,
		"offense": offense, "offenseScore": s.score[offense],
		"defense": defense, "defenseScore": s.score[defense],
		"home": s.home, "away": s.away, "period": s.period,
		"clock":    obj{"minutes": s.clock / 60, "seconds": s.clock % 60},
		"yardline": s.spot(offense, toGoal), "yardsToGoal": toGoal,
		"down": down, "distance": distance, "yardsGained": gained,
		"scoring": scoring, "playType": playType, "playText": text, "ppa": ppa,
	})
	// A rough made-up win-probability curve: the lead matters more as time runs out.
	elapsed := float64((min(s.period, 4)-1)*periodSecs+periodSecs-s.clock) / (4 * periodSecs)
	lead := float64(s.score[s.home] - s.score[s.away])
	chance := 1 / (1 + math.Exp(-lead*(0.08+0.25*elapsed)))
	s.wp = append(s.wp, obj{
		"gameId": s.gameID, "playId": id, "home": s.home, "away": s.away,
		"homeWinProbability": math.Round(chance*1000) / 1000, "playNumber": len(s.wp) + 1,
		// The real feed carries a betting line; it is here so tests prove it gets dropped.
		"spread": 0,
	})
}

// driveID builds the identifier shared by a drive and its plays.
func (s *sim) driveID() string { return fmt.Sprintf("%d%02d", s.gameID, s.driveNumber) }

// tick runs the clock and reports whether the current quarter just ended.
func (s *sim) tick(seconds int) bool {
	if s.period > 4 {
		return false // overtime is untimed
	}
	s.clock = max(0, s.clock-seconds)
	return s.clock == 0
}

// player picks a made-up name for a role on a team.
func (s *sim) player(name, role string) string {
	pool := players(name)[role]
	return pool[s.rng.IntN(len(pool))]
}
