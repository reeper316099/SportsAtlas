package guide

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/reeper316099/SportsAtlas/content"
	"github.com/reeper316099/SportsAtlas/internal/explain"
)

// TestShippedContent validates the real guides and everything that must line up with them.
func TestShippedContent(t *testing.T) {
	sports, err := Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	record, err := os.ReadFile("../../content/SOURCES.md")
	if err != nil {
		t.Fatal(err)
	}
	var football *Sport
	for i := range sports {
		sport := &sports[i]
		if sport.ID == "football" {
			football = sport
		}
		if _, err := content.Files.ReadFile("diagrams/" + sport.Field.DiagramID + ".svg"); err != nil {
			t.Errorf("%s: missing diagram: %v", sport.ID, err)
		}
		for _, source := range sport.Sources {
			if !strings.Contains(string(record), source.URL) || !strings.Contains(string(record), source.Accessed) {
				t.Errorf("%s: SOURCES.md does not record %s", sport.ID, source.ID)
			}
		}
	}
	if football == nil {
		t.Fatal("football guide missing")
	}
	for _, id := range explain.Terms {
		if !slices.ContainsFunc(football.Glossary, func(term Term) bool { return term.ID == id }) {
			t.Errorf("play explanations use %q but the glossary lacks it", id)
		}
	}
}
