// Package guide loads the sports guides, checks them, and answers glossary and quiz questions.
//
// Text may link to the glossary with [[term-id]] or [[term-id|words to show]].
package guide

// Sport is one guide, stored as content/sports/<id>.json.
type Sport struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Tagline      string     `json:"tagline"`
	LevelCovered string     `json:"levelCovered"`
	LastVerified string     `json:"lastVerified"` // YYYY-MM-DD
	Sources      []Source   `json:"sources"`
	Goal         Topic      `json:"goal"`
	HowItWorks   []Topic    `json:"howItWorks"`
	Scoring      []Score    `json:"scoring"`
	Field        Field      `json:"fieldOrCourt"`
	Positions    []Position `json:"positions"`
	KeyRules     []Topic    `json:"keyRules"`
	Penalties    []Penalty  `json:"commonPenaltiesOrViolations"`
	HowToWatch   []string   `json:"howToWatch"`
	Quiz         []Question `json:"quiz"`
	CheatSheet   []Block    `json:"cheatSheet"`
	FunFacts     []Topic    `json:"funFacts"`
	Glossary     []Term     `json:"-"` // loaded from content/glossary/<id>.json
}

// Source is an official page a fact was checked against.
type Source struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Accessed string `json:"accessed"`
}

// Topic is a titled piece of text. Refs names where it was checked, e.g. "rulebook: Rule 8-1".
type Topic struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	Refs  []Ref  `json:"refs"`
}

// Ref points to a place inside a source.
type Ref struct {
	Source string `json:"source"`
	Where  string `json:"where"`
}

// Score is one way to score.
type Score struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
	How    string `json:"how"`
	Refs   []Ref  `json:"refs"`
}

// Field describes the playing area.
type Field struct {
	Description string `json:"description"`
	DiagramID   string `json:"diagramId"`
	Refs        []Ref  `json:"refs"`
}

// Position is a job on the field.
type Position struct {
	Name  string `json:"name"`
	Job   string `json:"job"`
	Where string `json:"where"`
}

// Penalty is a common foul or violation.
type Penalty struct {
	Name        string `json:"name"`
	What        string `json:"what"`
	Consequence string `json:"consequence"`
	Refs        []Ref  `json:"refs"`
}

// Question is multiple choice. Answer is the index of the single correct choice.
type Question struct {
	Prompt      string   `json:"prompt"`
	Choices     []string `json:"choices"`
	Answer      int      `json:"answer"`
	Explanation string   `json:"explanation"`
}

// Block is one box on the cheat sheet.
type Block struct {
	Heading string   `json:"heading"`
	Lines   []string `json:"lines"`
}

// Term is a glossary entry.
type Term struct {
	ID         string   `json:"id"`
	Term       string   `json:"term"`
	Definition string   `json:"definition"`
	Example    string   `json:"example"`
	Aliases    []string `json:"aliases"`
}
