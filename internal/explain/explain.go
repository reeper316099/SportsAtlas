// Package explain turns a play's fields into plain-language sentences for newcomers.
//
// Every sentence comes from a fixed template and states only what the fields say, plus general
// rules of football. If a field is missing, the sentence that needs it is left out.
package explain

import (
	"fmt"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// Sentence is one line of explanation and the glossary terms it uses.
type Sentence struct {
	Text  string   `json:"text"`
	Terms []string `json:"terms"`
}

// Terms lists every glossary id used here; the football glossary must define all of them.
var Terms = []string{
	"down", "first-down", "goal-to-go", "touchdown", "sack", "incomplete-pass", "interception",
	"fumble", "turnover", "punt", "field-goal", "penalty", "kickoff", "timeout",
}

// say builds a sentence.
func say(text string, terms ...string) Sentence { return Sentence{Text: text, Terms: terms} }

// Play explains one play: the situation first, then what happened.
func Play(play *model.Play) []Sentence {
	var out []Sentence
	if s, ok := situation(play); ok {
		out = append(out, s)
	}
	return append(out, outcome(play)...)
}

var ordinals = map[int]string{1: "First", 2: "Second", 3: "Third", 4: "Fourth"}

// scrimmage is true for run and pass plays.
func scrimmage(play *model.Play) bool {
	return play.Category == model.Run || play.Category == model.Pass
}

// goalToGo is true when the goal line is closer than a new first down would be.
func goalToGo(play *model.Play) bool {
	return play.Distance != nil && play.YardsToGoal != nil && *play.Distance >= *play.YardsToGoal
}

// situation describes the down and distance, when both are known.
func situation(play *model.Play) (Sentence, bool) {
	if play.Down == nil || play.Distance == nil || *play.Distance < 1 || play.Offense == "" {
		return Sentence{}, false
	}
	name, ok := ordinals[*play.Down]
	if !ok || play.Category == model.Admin {
		return Sentence{}, false
	}
	if goalToGo(play) {
		return say(fmt.Sprintf("%s and goal: %s needs %s to score a touchdown.",
			name, play.Offense, yards(*play.Distance)), "down", "goal-to-go", "touchdown"), true
	}
	return say(fmt.Sprintf("%s down and %d: %s needs %s to earn a new set of four downs.",
		name, *play.Distance, play.Offense, yards(*play.Distance)), "down", "first-down"), true
}

// yards formats a count of yards.
func yards(n int) string {
	if n == 1 {
		return "1 yard"
	}
	return fmt.Sprintf("%d yards", n)
}

// movement describes gain or loss, if known.
func movement(subject string, gained *int) []Sentence {
	switch {
	case gained == nil:
		return nil
	case *gained > 0:
		return []Sentence{say(fmt.Sprintf("%s gained %s.", subject, yards(*gained)))}
	case *gained < 0:
		return []Sentence{say(fmt.Sprintf("%s lost %s.", subject, yards(-*gained)))}
	}
	return []Sentence{say(subject + " gained no yards.")}
}

// outcome picks the template for what happened. Unknown play types get no guess.
func outcome(play *model.Play) []Sentence {
	switch play.Type {
	case "Penalty":
		return []Sentence{say("A penalty was called on this play.", "penalty")}
	case "Timeout":
		return []Sentence{say("A timeout stopped the clock.", "timeout")}
	case "End Period", "End of Half", "End of Game", "End of Regulation":
		return []Sentence{say("This marks a break in the game, not a play.")}
	case "Kickoff":
		return []Sentence{say("A kickoff sends the ball to the other team to start a new possession.", "kickoff")}
	case "Punt":
		return []Sentence{say("The offense punted: it kicked the ball away to the other team.", "punt")}
	case "Field Goal Good":
		return []Sentence{say("The field goal was good, which is worth 3 points.", "field-goal")}
	case "Field Goal Missed":
		return []Sentence{say("The field goal was missed, so it scored no points.", "field-goal")}
	case "Fumble Recovery (Own)":
		return []Sentence{say("The ball was fumbled and the same team got it back.", "fumble")}
	case "Fumble", "Fumble Recovery (Opponent)", "Fumble Return Touchdown":
		out := []Sentence{say("The ball was fumbled.", "fumble")}
		if play.Turnover {
			out = append(out, say("The other team recovered it, which is a turnover.", "turnover"))
		}
		if play.Touchdown {
			out = append(out, say("It was returned for a touchdown, worth 6 points.", "touchdown"))
		}
		return out
	case "Interception", "Pass Interception", "Pass Interception Return", "Interception Return Touchdown":
		out := []Sentence{say("The pass was intercepted: a defender caught it, which is a turnover.",
			"interception", "turnover")}
		if play.Touchdown {
			out = append(out, say("It was returned for a touchdown, worth 6 points.", "touchdown"))
		}
		return out
	}
	if !scrimmage(play) {
		return nil
	}
	var out []Sentence
	switch play.Type {
	case "Pass Incompletion":
		out = []Sentence{say("The pass was incomplete: nobody on offense caught it.", "incomplete-pass")}
	case "Sack":
		out = []Sentence{say("The quarterback was tackled behind the starting spot, called a sack.", "sack")}
		if play.YardsGained != nil && *play.YardsGained < 0 {
			out = append(out, movement("The sack", play.YardsGained)...)
		}
	case "Rush", "Rushing Touchdown", "Two Point Rush":
		out = movement("The run", play.YardsGained)
	case "Pass Reception", "Pass Completion", "Passing Touchdown":
		out = movement("The pass", play.YardsGained)
	default:
		return nil
	}
	return append(out, consequence(play)...)
}

// consequence says what the result means: a touchdown, a first down, or a turnover on downs.
func consequence(play *model.Play) []Sentence {
	if play.Touchdown {
		return []Sentence{say("Touchdown: that is 6 points, before the extra try.", "touchdown")}
	}
	if play.Down == nil || play.Distance == nil || *play.Distance < 1 || play.Turnover {
		return nil
	}
	gained := 0
	switch {
	case play.Type == "Pass Incompletion":
	case play.YardsGained == nil:
		return nil
	default:
		gained = *play.YardsGained
	}
	switch {
	case gained >= *play.Distance && !goalToGo(play):
		return []Sentence{say("That is enough for a first down.", "first-down")}
	case gained < *play.Distance && *play.Down == 4:
		return []Sentence{say("That is short on fourth down, so the other team gets the ball.", "down", "turnover")}
	}
	return nil
}
