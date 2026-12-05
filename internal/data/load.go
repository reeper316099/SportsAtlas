// Package data loads and validates the season dataset that is compiled into the app.
package data

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"

	"github.com/reeper316099/SportsAtlas/internal/model"
)

const (
	schemaVersion = 1
	demoTeam      = "Example State"
	maxBytes      = 64 << 20 // far above any real season; stops a corrupt file eating memory
)

// Load decompresses, decodes and validates a dataset.
func Load(compressed []byte) (season *model.Season, err error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("open dataset: %w", err)
	}
	// defer runs when the function returns; a failed close must not be lost.
	defer func() {
		if closeErr := reader.Close(); closeErr != nil && err == nil {
			season, err = nil, fmt.Errorf("close dataset: %w", closeErr)
		}
	}()
	decoder := json.NewDecoder(io.LimitReader(reader, maxBytes))
	decoder.DisallowUnknownFields() // a field Go does not know means the pipeline and app disagree
	season = &model.Season{}
	if err := decoder.Decode(season); err != nil {
		return nil, fmt.Errorf("decode dataset: %w", err)
	}
	if err := Validate(season); err != nil {
		return nil, err
	}
	return season, nil
}

// Embedded loads the dataset built into this binary and checks it is the right kind.
func Embedded() (*model.Season, error) {
	season, err := Load(embedded)
	if err != nil {
		return nil, err
	}
	if season.Demo != demoBuild {
		return nil, fmt.Errorf("dataset demo=%t does not match this build (demo=%t)", season.Demo, demoBuild)
	}
	return season, nil
}
