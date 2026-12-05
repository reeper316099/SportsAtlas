package explain

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// n returns a pointer to a number.
func n(v int) *int { return &v }

// text joins an explanation into one string.
func text(play model.Play) string {
	var parts []string
	for _, s := range Play(&play) {
		parts = append(parts, s.Text)
	}
	return strings.Join(parts, " ")
}

// play builds a third-and-7 snap of the given type.
func play(category, kind string, gained *int) model.Play {
	return model.Play{
		Offense: "Example State", Down: n(3), Distance: n(7), YardsToGoal: n(60),
		Category: category, Type: kind, YardsGained: gained,
	}
}

const third = "Third down and 7: Example State needs 7 yards to earn a new set of four downs."

// TestTemplates pins the exact wording for each play type.
func TestTemplates(t *testing.T) {
	fourth := play(model.Run, "Rush", n(1))
	fourth.Down = n(4)
	goal := play(model.Run, "Rushing Touchdown", n(5))
	goal.Distance, goal.YardsToGoal, goal.Touchdown = n(5), n(5), true
	pick := play(model.Pass, "Interception Return Touchdown", n(0))
	pick.Turnover, pick.Touchdown = true, true
	lost := play(model.Other, "Fumble Recovery (Opponent)", nil)
	lost.Turnover = true

	cases := []struct {
		name string
		play model.Play
		want string
	}{
		{"first down", play(model.Pass, "Pass Reception", n(11)), third + " The pass gained 11 yards. That is enough for a first down."},
		{"short run", play(model.Run, "Rush", n(1)), third + " The run gained 1 yard."},
		{"loss", play(model.Run, "Rush", n(-2)), third + " The run lost 2 yards."},
		{"no gain", play(model.Run, "Rush", n(0)), third + " The run gained no yards."},
		{"missing yards", play(model.Run, "Rush", nil), third},
		{"incomplete", play(model.Pass, "Pass Incompletion", n(0)), third + " The pass was incomplete: nobody on offense caught it."},
		{"sack", play(model.Pass, "Sack", n(-6)), third + " The quarterback was tackled behind the starting spot, called a sack. The sack lost 6 yards."},
		{"fourth down stop", fourth, "Fourth down and 7: Example State needs 7 yards to earn a new set of four downs. The run gained 1 yard. That is short on fourth down, so the other team gets the ball."},
		{"goal to go touchdown", goal, "Third and goal: Example State needs 5 yards to score a touchdown. The run gained 5 yards. Touchdown: that is 6 points, before the extra try."},
		{"pick six", pick, third + " The pass was intercepted: a defender caught it, which is a turnover. It was returned for a touchdown, worth 6 points."},
		{"lost fumble", lost, third + " The ball was fumbled. The other team recovered it, which is a turnover."},
		{"own fumble", play(model.Other, "Fumble Recovery (Own)", nil), third + " The ball was fumbled and the same team got it back."},
		{"penalty", play(model.Penalty, "Penalty", n(5)), third + " A penalty was called on this play."},
		{"punt", play(model.Special, "Punt", nil), third + " The offense punted: it kicked the ball away to the other team."},
		{"good kick", play(model.Special, "Field Goal Good", nil), third + " The field goal was good, which is worth 3 points."},
		{"missed kick", play(model.Special, "Field Goal Missed", nil), third + " The field goal was missed, so it scored no points."},
		{"kickoff", model.Play{Type: "Kickoff", Category: model.Special}, "A kickoff sends the ball to the other team to start a new possession."},
		{"timeout", model.Play{Type: "Timeout", Category: model.Admin}, "A timeout stopped the clock."},
		{"break", model.Play{Type: "End Period", Category: model.Admin}, "This marks a break in the game, not a play."},
		{"unknown type", model.Play{Type: "Something New", Category: model.Other}, ""},
		{"nothing known", model.Play{}, ""},
	}
	for _, c := range cases {
		if got := text(c.play); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestNoInventedNumbers checks every yardage in a sentence came from the play's own fields.
func TestNoInventedNumbers(t *testing.T) {
	kinds := []string{"Rush", "Pass Reception", "Pass Incompletion", "Sack", "Penalty", "Punt"}
	yardage := regexp.MustCompile(`(\d+) yards?`)
	rapid.Check(t, func(t *rapid.T) {
		optional := func(name string) *int {
			if rapid.Bool().Draw(t, name+"?") {
				return n(rapid.IntRange(-99, 99).Draw(t, name))
			}
			return nil
		}
		p := model.Play{
			Offense: "X", Type: rapid.SampledFrom(kinds).Draw(t, "type"),
			Category: rapid.SampledFrom([]string{model.Run, model.Pass}).Draw(t, "category"),
			Down:     optional("down"), Distance: optional("distance"), YardsGained: optional("gained"),
		}
		var allowed []int
		for _, field := range []*int{p.Distance, p.YardsGained} {
			if field != nil {
				allowed = append(allowed, abs(*field))
			}
		}
		for _, sentence := range Play(&p) {
			for _, match := range yardage.FindAllStringSubmatch(sentence.Text, -1) {
				value, err := strconv.Atoi(match[1])
				if err != nil || !slices.Contains(allowed, value) {
					t.Fatalf("sentence %q has a number not in the play %v", sentence.Text, allowed)
				}
			}
			for _, term := range sentence.Terms {
				if !slices.Contains(Terms, term) {
					t.Fatalf("unlisted glossary term %q", term)
				}
			}
		}
	})
}

// abs returns the size of a number without its sign.
func abs(v int) int { return max(v, -v) }
