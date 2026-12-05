//go:build !realdata

// The line above is a "build tag": this file is compiled only when -tags realdata is NOT given.

package data

import _ "embed" // required for the go:embed directive below

//go:embed demo/season.json.gz
var embedded []byte

// A variable rather than a constant keeps linters from "simplifying" the check for one build.
var demoBuild = true
