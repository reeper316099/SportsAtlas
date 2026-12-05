package main

import (
	"fmt"
	"strings"
)

// drive plays one possession and returns where the next team starts (yards to its goal).
func (s *sim) drive(offense string, start int) (next int) {
	s.driveNumber++
	s.playedIn = 0
	defense := s.other(offense)
	startPeriod, startClock := s.period, s.clock
	startScore, startAllowed := s.score[offense], s.score[defense]
	toGoal, down, distance := start, 1, min(10, start)
	box := s.box[offense]
	result := ""

	for result == "" {
		if down == 4 && (distance > 2 || toGoal >= 60) {
			result, next = s.kick(offense, toGoal, distance)
			break
		}
		gained, kind, text := s.scrimmage(offense, toGoal)
		seconds := s.between(18, 40)
		box.possession += min(seconds, s.clock)
		expired := s.tick(seconds)

		switch kind {
		case "Penalty":
			box.penalties++
			box.penaltyYds += abs(gained)
			s.record(offense, kind, text, down, distance, toGoal, gained, false)
			toGoal, distance = toGoal-gained, distance-gained
			if distance <= 0 {
				down, distance = 1, min(10, toGoal)
				box.firstDowns++
			}
		case "Interception", "Fumble Recovery (Opponent)":
			box.turnovers++
			if kind == "Interception" {
				box.passAtt++
				s.credit(offense, kind, 0, false)
			}
			s.record(offense, kind, text, down, distance, toGoal, 0, false)
			result = map[string]string{"Interception": "INT", "Fumble Recovery (Opponent)": "FUMBLE"}[kind]
			next = clamp(100-toGoal, 1, 99)
		default:
			converted := gained >= distance
			rolled := gained
			s.countDown(box, down, converted)
			if gained >= toGoal {
				gained = toGoal
				s.addPoints(offense, 7)
				touchdown := "Rushing Touchdown"
				if kind == "Pass Reception" {
					touchdown = "Passing Touchdown"
				}
				// The run or catch was cut short at the goal line, so the text must say so too.
				text = strings.Replace(text, fmt.Sprintf("for %d yds", rolled), fmt.Sprintf("for %d yds", gained), 1)
				s.credit(offense, kind, gained, true)
				s.addYards(box, kind, gained)
				box.firstDowns++
				s.record(offense, touchdown, text+" for a TD (kick good)", down, distance, toGoal, gained, true)
				toGoal = 0
				result, next = "TD", 75
				break
			}
			s.addYards(box, kind, gained)
			s.credit(offense, kind, gained, false)
			s.record(offense, kind, text, down, distance, toGoal, gained, false)
			toGoal -= gained
			switch {
			case converted:
				box.firstDowns++
				down, distance = 1, min(10, toGoal)
			case down == 4:
				result, next = "DOWNS", clamp(100-toGoal, 1, 99)
			default:
				down, distance = down+1, distance-gained
			}
		}

		if expired && result == "" && (s.period == 2 || s.period == 4) {
			result = map[int]string{2: "END OF HALF", 4: "END OF GAME"}[s.period]
		}
		if expired && (s.period == 1 || s.period == 3) {
			s.endPeriod(offense, toGoal)
		}
	}

	s.drives = append(s.drives, obj{
		"id": s.driveID(), "gameId": s.gameID, "offense": offense, "defense": defense,
		"driveNumber": s.driveNumber, "scoring": result == "TD" || result == "FG",
		"startPeriod": startPeriod, "startYardsToGoal": start,
		"startTime": obj{"minutes": startClock / 60, "seconds": startClock % 60},
		"endPeriod": s.period, "endYardsToGoal": toGoal,
		"endTime": obj{"minutes": s.clock / 60, "seconds": s.clock % 60},
		"elapsed": elapsed(startPeriod, startClock, s.period, s.clock),
		"plays":   s.playedIn, "yards": start - toGoal, "driveResult": result,
		"isHomeOffense":     offense == s.home,
		"startOffenseScore": startScore, "startDefenseScore": startAllowed,
		"endOffenseScore": s.score[offense], "endDefenseScore": s.score[defense],
	})
	return next
}

// kick handles fourth down with either a field goal try or a punt.
func (s *sim) kick(offense string, toGoal, distance int) (result string, next int) {
	s.tick(s.between(6, 12))
	if toGoal <= 35 {
		kicker := s.player(offense, "K")
		if s.rng.IntN(4) != 0 {
			s.addPoints(offense, 3)
			s.count(offense, kicker, "kicking", "FG", 1)
			s.record(offense, "Field Goal Good", fmt.Sprintf("%s %d yd FG GOOD", kicker, toGoal+17), 4, distance, toGoal, 0, true)
			return "FG", 75
		}
		s.record(offense, "Field Goal Missed", fmt.Sprintf("%s %d yd FG MISSED", kicker, toGoal+17), 4, distance, toGoal, 0, false)
		return "MISSED FG", clamp(100-toGoal, 1, 80)
	}
	yards := s.between(35, 50)
	s.record(offense, "Punt", fmt.Sprintf("%s punt for %d yds", s.player(offense, "K"), yards), 4, distance, toGoal, 0, false)
	return "PUNT", clamp(100-(toGoal-yards), 20, 99)
}

// scrimmage rolls the outcome of one ordinary snap.
func (s *sim) scrimmage(offense string, toGoal int) (gained int, kind, text string) {
	roll := s.rng.IntN(100)
	quarterback := s.player(offense, "QB")
	s.passer = quarterback
	switch {
	case roll < 5:
		yards := []int{-10, -5, 5, 10, 15}[s.rng.IntN(5)]
		yards = clamp(yards, toGoal-99, toGoal-1)
		return yards, "Penalty", fmt.Sprintf("PENALTY, %d yards", abs(yards))
	case roll < 7:
		return 0, "Interception", quarterback + " pass intercepted"
	case roll < 8:
		return 0, "Fumble Recovery (Opponent)", s.player(offense, "RB") + " fumble, recovered by the defense"
	case roll < 13:
		loss := -min(s.between(3, 9), 100-toGoal)
		return loss, "Sack", fmt.Sprintf("%s sacked for a loss of %d", quarterback, -loss)
	case roll < 56:
		yards := s.gain(toGoal)
		s.rusher = s.player(offense, "RB")
		return yards, "Rush", fmt.Sprintf("%s run for %d yds", s.rusher, yards)
	case roll < 76:
		return 0, "Pass Incompletion", quarterback + " pass incomplete"
	default:
		yards := s.gain(toGoal) + 4
		s.receiver = s.player(offense, "WR")
		return yards, "Pass Reception", fmt.Sprintf("%s pass complete to %s for %d yds", quarterback, s.receiver, yards)
	}
}

// gain picks yards for a run or catch, with an occasional long one.
func (s *sim) gain(toGoal int) int {
	yards := s.between(-2, 9)
	if s.rng.IntN(12) == 0 {
		yards = s.between(15, 55)
	}
	return max(yards, toGoal-99)
}

// addYards applies college scoring rules: a sack counts against rushing yards.
func (s *sim) addYards(box *boxScore, kind string, gained int) {
	switch kind {
	case "Rush", "Sack":
		box.rushAtt++
		box.rushYds += gained
	case "Pass Reception":
		box.passAtt++
		box.passCmp++
		box.passYds += gained
	case "Pass Incompletion":
		box.passAtt++
	}
}

// countDown tracks third and fourth down attempts for the box score.
func (s *sim) countDown(box *boxScore, down int, converted bool) {
	made := 0
	if converted {
		made = 1
	}
	switch down {
	case 3:
		box.third++
		box.thirdMade += made
	case 4:
		box.fourth++
		box.fourthMade += made
	}
}

// endPeriod records the quarter break and resets the clock.
func (s *sim) endPeriod(offense string, toGoal int) {
	s.record(offense, "End Period", fmt.Sprintf("End of quarter %d", s.period), 0, 0, toGoal, 0, false)
	s.period++
	s.clock = periodSecs
}

// elapsed measures how long a drive took, including a quarter break.
func elapsed(startPeriod, startClock, endPeriod, endClock int) obj {
	seconds := max(0, (endPeriod-startPeriod)*periodSecs+startClock-endClock)
	return obj{"minutes": seconds / 60, "seconds": seconds % 60}
}

// abs returns the size of a number without its sign.
func abs(n int) int { return max(n, -n) }

// clamp keeps a number inside a range.
func clamp(n, low, high int) int { return min(max(n, low), high) }
