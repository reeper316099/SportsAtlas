package export

import (
	"strings"
	"testing"

	"github.com/reeper316099/SportsAtlas/internal/guide"
)

// TestCheatSheet checks that links become words and that markup in text is escaped.
func TestCheatSheet(t *testing.T) {
	sport := &guide.Sport{
		Name:       "Orbball",
		CheatSheet: []guide.Block{{Heading: "Basics", Lines: []string{"[[orb]], [[orb|spheres]] <script>"}}},
		Glossary:   []guide.Term{{ID: "orb", Term: "Orb"}},
	}
	page, err := CheatSheet(sport, "Unofficial.")
	if err != nil {
		t.Fatal(err)
	}
	got := string(page)
	for _, want := range []string{"Orb, spheres &lt;script&gt;", "Unofficial.", "Orbball cheat sheet"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(got, "[[") || strings.Contains(got, "<script>") {
		t.Error("raw link or script left in the page")
	}
}
