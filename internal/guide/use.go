package guide

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Graded is the result for one question.
type Graded struct {
	Correct     bool   `json:"correct"`
	Answer      int    `json:"answer"`
	Explanation string `json:"explanation"`
}

// Grade scores one chosen index per question; -1 means skipped.
func Grade(quiz []Question, chosen []int) (results []Graded, score int, err error) {
	if len(chosen) != len(quiz) {
		return nil, 0, fmt.Errorf("got %d answers for %d questions", len(chosen), len(quiz))
	}
	// The two lists have equal length (checked above), so quiz[i] is always in range.
	for i, pick := range chosen {
		q := quiz[i] //nolint:gosec
		if pick < -1 || pick >= len(q.Choices) {
			return nil, 0, fmt.Errorf("question %d: no choice %d", i+1, pick)
		}
		correct := pick == q.Answer
		if correct {
			score++
		}
		results = append(results, Graded{Correct: correct, Answer: q.Answer, Explanation: q.Explanation})
	}
	return results, score, nil
}

// Hit is one glossary search result.
type Hit struct {
	Sport string `json:"sport"`
	Term  Term   `json:"term"`
	rank  int
}

// Search finds terms across sports: name starts with the query first, then name or alias
// contains it, then the definition does.
func Search(sports []Sport, query string) []Hit {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	var hits []Hit
	for _, sport := range sports {
		for _, term := range sport.Glossary {
			names := strings.ToLower(strings.Join(append([]string{term.Term}, term.Aliases...), "\n"))
			hit := Hit{Sport: sport.ID, Term: term}
			switch {
			case strings.HasPrefix(names, query):
				hit.rank = 0
			case strings.Contains(names, query):
				hit.rank = 1
			case strings.Contains(strings.ToLower(term.Definition), query):
				hit.rank = 2
			default:
				continue
			}
			hits = append(hits, hit)
		}
	}
	slices.SortStableFunc(hits, func(a, b Hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.Term.Term, b.Term.Term), cmp.Compare(a.Sport, b.Sport))
	})
	return hits
}
