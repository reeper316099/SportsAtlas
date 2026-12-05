//go:build realdata

// Compiled only with -tags realdata. The file below is private and gitignored; if it is
// missing the build fails, which is better than silently shipping the wrong data.

package data

import _ "embed" // required for the go:embed directive below

//go:embed real/season.json.gz
var embedded []byte

// A variable rather than a constant keeps linters from "simplifying" the check for one build.
var demoBuild = false
