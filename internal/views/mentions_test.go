package views

import (
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// TestMentions checks that only an unambiguous, complete spelling links to a player.
func TestMentions(t *testing.T) {
	seven, nine := 7, 9
	names := newMatcher([]model.Player{
		{Name: "Jane Doe Jr.", Jersey: &seven},
		{Name: "Sam Twin", Jersey: &nine},
		{Name: "Sam Twin", Jersey: &nine},
	})
	cases := map[string]int{
		"#7 J.Doe rush for 3":     1,
		"Jane Doe Jr. rush":       1,
		"#8 J.Doe rush":           0, // another number: probably the other team
		"#7 J.Doering rush":       0, // part of a longer name
		"J.Doe 30 yd FG":          0, // no number, so it could be anyone
		"#9 S.Twin tackle":        0, // two roster entries fit
		"#17 J.Doe, #7 J.Doe too": 1,
	}
	for text, want := range cases {
		if got := names.find(&text); len(got) != want {
			t.Errorf("%q: got %+v, want %d", text, got, want)
		}
	}
	if len(names.find(nil)) != 0 {
		t.Error("missing text must give no mentions")
	}
}
