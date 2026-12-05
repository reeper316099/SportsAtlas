package guide

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Load reads every sports/*.json and its glossary from a file system. fs.FS is an interface,
// so the same code reads embedded files in the app and in-memory files in tests.
func Load(files fs.FS) ([]Sport, error) {
	names, err := fs.Glob(files, "sports/*.json")
	if err != nil {
		return nil, fmt.Errorf("list guides: %w", err)
	}
	slices.Sort(names)
	var sports []Sport
	var problems []error
	for _, name := range names {
		var sport Sport
		if err := decode(files, name, &sport); err != nil {
			return nil, err
		}
		if err := decode(files, "glossary/"+path.Base(name), &sport.Glossary); err != nil {
			return nil, err
		}
		if sport.ID+".json" != path.Base(name) {
			problems = append(problems, fmt.Errorf("%s: id %q does not match the file name", name, sport.ID))
		}
		problems = append(problems, Validate(&sport))
		sports = append(sports, sport)
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return sports, nil
}

// decode reads one JSON file, rejecting unknown fields so typos are caught.
func decode(files fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(files, name)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	return nil
}

var link = regexp.MustCompile(`\[\[([^\]|]*)(?:\|[^\]]*)?\]\]`)

// Links returns the glossary ids a piece of text points to.
func Links(text string) []string {
	var ids []string
	for _, match := range link.FindAllStringSubmatch(text, -1) {
		ids = append(ids, match[1])
	}
	return ids
}

// checker collects problems for one sport.
type checker struct {
	sport    string
	sources  map[string]bool
	terms    map[string]bool
	problems []error
}

// fail records a problem.
func (c *checker) fail(format string, args ...any) {
	c.problems = append(c.problems, fmt.Errorf("%s: "+format, append([]any{c.sport}, args...)...))
}

// text requires non-empty text whose glossary links all resolve.
func (c *checker) text(where, value string) {
	if strings.TrimSpace(value) == "" {
		c.fail("%s is empty", where)
	}
	for _, id := range Links(value) {
		if !c.terms[id] {
			c.fail("%s links to unknown term %q", where, id)
		}
	}
}

// refs requires at least one reference to a listed source.
func (c *checker) refs(where string, refs []Ref) {
	if len(refs) == 0 {
		c.fail("%s has no recorded source", where)
	}
	for _, ref := range refs {
		if !c.sources[ref.Source] || ref.Where == "" {
			c.fail("%s has a bad reference %+v", where, ref)
		}
	}
}

// date requires YYYY-MM-DD.
func (c *checker) date(where, value string) {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		c.fail("%s is not a YYYY-MM-DD date: %q", where, value)
	}
}

// Validate checks structure, links, quizzes and that every rule has a source.
func Validate(sport *Sport) error {
	c := &checker{sport: sport.ID, sources: map[string]bool{}, terms: map[string]bool{}}
	for _, source := range sport.Sources {
		address, err := url.Parse(source.URL)
		if source.ID == "" || source.Title == "" || err != nil || address.Scheme != "https" || c.sources[source.ID] {
			c.fail("bad or repeated source %q", source.ID)
		}
		c.date("source accessed", source.Accessed)
		c.sources[source.ID] = true
	}
	for _, term := range sport.Glossary {
		if term.ID == "" || c.terms[term.ID] {
			c.fail("bad or repeated term id %q", term.ID)
		}
		c.terms[term.ID] = true
	}
	for _, term := range sport.Glossary {
		c.text("term "+term.ID, term.Term)
		c.text("definition of "+term.ID, term.Definition)
		c.text("example for "+term.ID, term.Example)
	}
	for where, value := range map[string]string{
		"name": sport.Name, "tagline": sport.Tagline, "levelCovered": sport.LevelCovered,
		"field description": sport.Field.Description, "diagramId": sport.Field.DiagramID,
	} {
		c.text(where, value)
	}
	c.date("lastVerified", sport.LastVerified)
	c.topics("goal", []Topic{sport.Goal})
	c.topics("howItWorks", sport.HowItWorks)
	c.topics("keyRules", sport.KeyRules)
	c.refs("field", sport.Field.Refs)
	for _, fact := range sport.FunFacts {
		c.text("fun fact", fact.Text)
		c.refs("fun fact", fact.Refs)
	}
	for _, score := range sport.Scoring {
		c.text("scoring "+score.Name, score.How)
		c.refs("scoring "+score.Name, score.Refs)
		if score.Points < 1 {
			c.fail("scoring %s has no points", score.Name)
		}
	}
	for _, position := range sport.Positions {
		c.text("position "+position.Name, position.Job)
		c.text("position "+position.Name, position.Where)
	}
	for _, penalty := range sport.Penalties {
		c.text("penalty "+penalty.Name, penalty.What)
		c.text("penalty "+penalty.Name, penalty.Consequence)
		c.refs("penalty "+penalty.Name, penalty.Refs)
	}
	if n := len(sport.HowToWatch); n < 5 || n > 8 {
		c.fail("howToWatch needs 5 to 8 tips, has %d", n)
	}
	for _, tip := range sport.HowToWatch {
		c.text("tip", tip)
	}
	c.quiz(sport.Quiz)
	if len(sport.Scoring) == 0 || len(sport.Positions) == 0 || len(sport.Penalties) == 0 || len(sport.CheatSheet) == 0 {
		c.fail("a required section is empty")
	}
	for _, block := range sport.CheatSheet {
		c.text("cheat sheet heading", block.Heading)
		for _, line := range block.Lines {
			c.text("cheat sheet line", line)
		}
	}
	return errors.Join(c.problems...)
}

// topics checks a list of sourced text sections.
func (c *checker) topics(section string, topics []Topic) {
	if len(topics) == 0 {
		c.fail("%s is empty", section)
	}
	for _, topic := range topics {
		c.text(section+" title", topic.Title)
		c.text(section+" "+topic.Title, topic.Text)
		c.refs(section+" "+topic.Title, topic.Refs)
	}
}

// quiz requires distinct choices and exactly one valid answer.
func (c *checker) quiz(questions []Question) {
	if len(questions) == 0 {
		c.fail("quiz is empty")
	}
	for i, q := range questions {
		where := fmt.Sprintf("question %d", i+1)
		c.text(where, q.Prompt)
		c.text(where+" explanation", q.Explanation)
		seen := map[string]bool{}
		for _, choice := range q.Choices {
			c.text(where+" choice", choice)
			if seen[choice] {
				c.fail("%s repeats a choice", where)
			}
			seen[choice] = true
		}
		if len(q.Choices) < 2 || q.Answer < 0 || q.Answer >= len(q.Choices) {
			c.fail("%s has no single valid answer", where)
		}
	}
}
