// Package export writes a cheat sheet as one standalone HTML page that works without the app.
package export

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"

	"github.com/reeper316099/SportsAtlas/internal/guide"
)

// shownLink matches [[id]] and [[id|words]].
var shownLink = regexp.MustCompile(`\[\[([^\]|]*)(?:\|([^\]]*))?\]\]`)

// page is the whole sheet. html/template escapes every value, so guide text cannot inject markup.
var page = template.Must(template.New("sheet").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{{.Name}} cheat sheet</title>
<style>
body { font: 10pt/1.35 system-ui, sans-serif; margin: 12mm; color: #111; }
h1 { margin: 0; font-size: 18pt; }
h2 { margin: 0 0 3px; font-size: 11pt; border-bottom: 2px solid #8f0000; }
.grid { columns: 3 55mm; column-gap: 6mm; margin-top: 4mm; }
section { break-inside: avoid; margin-bottom: 4mm; }
ul { margin: 0; padding-left: 4mm; }
footer { margin-top: 4mm; font-size: 8pt; color: #444; }
@page { margin: 8mm; }
@media print { body { margin: 0; } }
</style>
</head>
<body>
<h1>{{.Name}} cheat sheet</h1>
<p>{{.Level}} Last checked {{.Checked}}.</p>
<div class="grid">
{{range .Blocks}}<section><h2>{{.Heading}}</h2><ul>{{range .Lines}}<li>{{.}}</li>{{end}}</ul></section>
{{end}}</div>
<footer>
{{range .Sources}}<div>Source: {{.Title}}, accessed {{.Accessed}}: {{.URL}}</div>
{{end}}<div>{{.Disclaimer}}</div>
<div>Original text, CC BY 4.0.</div>
</footer>
</body>
</html>
`))

// plain replaces glossary links with the words a reader should see.
func plain(sport *guide.Sport, text string) string {
	return shownLink.ReplaceAllStringFunc(text, func(match string) string {
		parts := shownLink.FindStringSubmatch(match)
		if parts[2] != "" {
			return parts[2]
		}
		for _, term := range sport.Glossary {
			if term.ID == parts[1] {
				return term.Term
			}
		}
		return parts[1]
	})
}

// CheatSheet renders one sport's cheat sheet.
func CheatSheet(sport *guide.Sport, disclaimer string) ([]byte, error) {
	blocks := make([]guide.Block, 0, len(sport.CheatSheet))
	for _, block := range sport.CheatSheet {
		lines := make([]string, 0, len(block.Lines))
		for _, line := range block.Lines {
			lines = append(lines, plain(sport, line))
		}
		blocks = append(blocks, guide.Block{Heading: plain(sport, block.Heading), Lines: lines})
	}
	var out bytes.Buffer
	err := page.Execute(&out, map[string]any{
		"Name": sport.Name, "Level": sport.LevelCovered, "Checked": sport.LastVerified,
		"Blocks": blocks, "Sources": sport.Sources, "Disclaimer": disclaimer,
	})
	if err != nil {
		return nil, fmt.Errorf("render cheat sheet: %w", err)
	}
	return out.Bytes(), nil
}
