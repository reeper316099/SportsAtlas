// Command fixturegen writes a made-up season shaped like CFBD API responses.
// Every team, player and score in its output is invented.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// main parses the output folder and writes the files.
func main() {
	out := flag.String("out", "fixtures/synthetic/api", "output folder")
	flag.Parse()
	if err := write(*out); err != nil {
		log.Fatalf("fixturegen: %v", err)
	}
}

// write generates the season and saves one JSON file per fake API response.
func write(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		// %w "wraps" the error so callers can still inspect the original cause.
		return fmt.Errorf("create %s: %w", dir, err)
	}
	for name, body := range generate() {
		raw, err := json.Marshal(body) // map keys are sorted, so output is stable
		if err != nil {
			return fmt.Errorf("encode %s: %w", name, err)
		}
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return nil
}
