package guide

import (
	"encoding/json"
	"testing"
	"testing/fstest"
)

// sample is a made-up sport, so engine tests do not depend on real rules.
func sample() Sport {
	refs := []Ref{{Source: "book", Where: "page 1"}}
	topic := Topic{Title: "T", Text: "Move the [[orb]].", Refs: refs}
	return Sport{
		ID: "orbball", Name: "Orbball", Tagline: "t", LevelCovered: "made up", LastVerified: "2099-01-01",
		Sources: []Source{{ID: "book", Title: "Book", URL: "https://example.invalid/b", Accessed: "2099-01-01"}},
		Goal:    topic, HowItWorks: []Topic{topic}, KeyRules: []Topic{topic},
		Scoring:    []Score{{Name: "Goal", Points: 1, How: "h", Refs: refs}},
		Field:      Field{Description: "d", DiagramID: "orb-field", Refs: refs},
		Positions:  []Position{{Name: "P", Job: "j", Where: "w"}},
		Penalties:  []Penalty{{Name: "F", What: "w", Consequence: "c", Refs: refs}},
		HowToWatch: []string{"1", "2", "3", "4", "5"},
		Quiz:       []Question{{Prompt: "p", Choices: []string{"a", "b"}, Answer: 1, Explanation: "e"}},
		CheatSheet: []Block{{Heading: "h", Lines: []string{"l"}}},
		Glossary:   []Term{{ID: "orb", Term: "Orb", Definition: "The ball.", Example: "x", Aliases: []string{"sphere"}}},
	}
}

// TestLoadReadsGuideAndGlossary round-trips the sample through files.
func TestLoadReadsGuideAndGlossary(t *testing.T) {
	sport := sample()
	body, err := json.Marshal(sport)
	if err != nil {
		t.Fatal(err)
	}
	terms, err := json.Marshal(sport.Glossary)
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"sports/orbball.json": {Data: body}, "glossary/orbball.json": {Data: terms}}
	sports, err := Load(files)
	if err != nil || len(sports) != 1 || len(sports[0].Glossary) != 1 {
		t.Fatalf("Load = %d sports, %v", len(sports), err)
	}
	files["sports/orbball.json"] = &fstest.MapFile{Data: []byte(`{"surprise":1}`)}
	if _, err := Load(files); err == nil {
		t.Error("unknown field accepted")
	}
}

// TestValidateRejects damages the sample one way at a time.
func TestValidateRejects(t *testing.T) {
	good := sample()
	if err := Validate(&good); err != nil {
		t.Fatalf("sample should be valid: %v", err)
	}
	cases := map[string]func(*Sport){
		"broken link":      func(s *Sport) { s.Goal.Text = "[[nothing]]" },
		"rule no source":   func(s *Sport) { s.KeyRules[0].Refs = nil },
		"unknown source":   func(s *Sport) { s.Scoring[0].Refs = []Ref{{Source: "blog", Where: "x"}} },
		"answer too high":  func(s *Sport) { s.Quiz[0].Answer = 2 },
		"repeated choice":  func(s *Sport) { s.Quiz[0].Choices = []string{"a", "a"} },
		"too few tips":     func(s *Sport) { s.HowToWatch = s.HowToWatch[:4] },
		"bad date":         func(s *Sport) { s.LastVerified = "yesterday" },
		"insecure source":  func(s *Sport) { s.Sources[0].URL = "http://example.invalid" },
		"repeated term":    func(s *Sport) { s.Glossary = append(s.Glossary, s.Glossary[0]) },
		"missing position": func(s *Sport) { s.Positions = nil },
	}
	for name, damage := range cases {
		sport := sample()
		damage(&sport)
		if Validate(&sport) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestGradeAndSearch checks scoring, bad input and result ranking.
func TestGradeAndSearch(t *testing.T) {
	sport := sample()
	results, score, err := Grade(sport.Quiz, []int{1})
	if err != nil || score != 1 || !results[0].Correct {
		t.Errorf("Grade = %+v %d %v", results, score, err)
	}
	if _, score, err = Grade(sport.Quiz, []int{-1}); err != nil || score != 0 {
		t.Errorf("skipped answer: %d %v", score, err)
	}
	for _, bad := range [][]int{{}, {5}, {-2}} {
		if _, _, err := Grade(sport.Quiz, bad); err == nil {
			t.Errorf("Grade accepted %v", bad)
		}
	}
	sport.Glossary = append(sport.Glossary, Term{ID: "z", Term: "Zone", Definition: "Where the orb goes."})
	hits := Search([]Sport{sport}, "ORB")
	if len(hits) != 2 || hits[0].Term.ID != "orb" || hits[1].Term.ID != "z" {
		t.Errorf("Search = %+v", hits)
	}
	if len(Search([]Sport{sport}, "sphere")) != 1 || len(Search([]Sport{sport}, "  ")) != 0 {
		t.Error("alias or blank search wrong")
	}
}
