package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoNetworkImports keeps the app offline: none of our own code may import a network package.
func TestNoNetworkImports(t *testing.T) {
	checked := 0
	for _, root := range []string{".", "internal", "content", "cmd"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && root == "." && path != "." {
				return filepath.SkipDir // "." means only the top-level files
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			checked++
			for _, spec := range file.Imports {
				name, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				if name == "net" || strings.HasPrefix(name, "net/") && name != "net/url" {
					t.Errorf("%s imports %s", path, name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < 10 {
		t.Fatalf("only %d files checked; the walk is looking in the wrong place", checked)
	}
}

// TestSportIDCannotBeAPath checks that text from the frontend never chooses a file.
func TestSportIDCannotBeAPath(t *testing.T) {
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../football", "football/../../etc/passwd", `..\football`, "/etc/passwd"} {
		if _, err := app.cheatSheet(id); err == nil {
			t.Errorf("cheatSheet(%q) was accepted", id)
		}
		// An unknown id must fail before any save dialog or file write.
		if path, err := app.ExportCheatSheet(id); err == nil || path != "" {
			t.Errorf("ExportCheatSheet(%q) = %q, %v", id, path, err)
		}
	}
}
