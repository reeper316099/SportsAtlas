package views

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

// Mention says a play's text names one of our players. Match is the exact piece of the text.
type Mention struct {
	Name  string `json:"name"`
	Match string `json:"match"`
}

// matcher finds our players in play text. It never guesses: a spelling that could mean two
// roster entries is not used at all.
type matcher struct {
	spellings map[string]string // text such as "#7 J.Doe" or "Jane Doe" -> roster name
}

// suffixes are dropped from a last name, since play text may or may not include them.
var suffixes = map[string]bool{"Jr.": true, "Jr": true, "Sr.": true, "Sr": true,
	"II": true, "III": true, "IV": true, "V": true}

// shortForm is the "#7 J.Doe" spelling, or "" when the roster entry lacks what it needs.
func shortForm(player model.Player) string {
	parts := strings.Fields(player.Name)
	for len(parts) > 1 && suffixes[parts[len(parts)-1]] {
		parts = parts[:len(parts)-1]
	}
	if player.Jersey == nil || len(parts) < 2 {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(parts[0])
	return fmt.Sprintf("#%d %c.%s", *player.Jersey, first, strings.Join(parts[1:], " "))
}

// newMatcher prepares the spellings for a roster.
func newMatcher(roster []model.Player) matcher {
	count := map[string]int{}
	owner := map[string]string{}
	for _, player := range roster {
		for _, spelling := range []string{shortForm(player), player.Name} {
			if spelling != "" {
				count[spelling]++
				owner[spelling] = player.Name
			}
		}
	}
	for spelling, n := range count {
		if n > 1 {
			delete(owner, spelling)
		}
	}
	return matcher{spellings: owner}
}

// wholeWord reports whether text[start:end] is not just part of a longer name.
func wholeWord(text string, start, end int) bool {
	joins := func(r rune) bool { return unicode.IsLetter(r) || r == '\'' || r == '-' }
	before, _ := utf8.DecodeLastRuneInString(text[:start])
	after, _ := utf8.DecodeRuneInString(text[end:])
	return (start == 0 || !joins(before)) && (end == len(text) || !joins(after))
}

// find lists each of our players named in the text once.
func (m matcher) find(text *string) []Mention {
	out := []Mention{}
	if text == nil {
		return out
	}
	seen := map[string]bool{}
	for spelling, name := range m.spellings {
		at := strings.Index(*text, spelling)
		if at < 0 || seen[name] || !wholeWord(*text, at, at+len(spelling)) {
			continue
		}
		seen[name] = true
		out = append(out, Mention{Name: name, Match: spelling})
	}
	slices.SortFunc(out, func(a, b Mention) int { return cmp.Compare(a.Name, b.Name) })
	return out
}
