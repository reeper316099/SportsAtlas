// Package content embeds the original sports guides into the app.
package content

import "embed" // required for the go:embed directive below

// Files holds the guides, glossaries and diagrams.
//
//go:embed sports glossary diagrams
var Files embed.FS
