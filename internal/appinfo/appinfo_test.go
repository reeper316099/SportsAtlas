package appinfo

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestNameMatchesWailsConfig catches a rename that misses wails.json, which cannot read Go constants.
func TestNameMatchesWailsConfig(t *testing.T) {
	raw, err := os.ReadFile("../../wails.json")
	if err != nil {
		t.Fatalf("read wails.json: %v", err)
	}
	var cfg struct {
		Name           string `json:"name"`
		OutputFilename string `json:"outputfilename"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse wails.json: %v", err)
	}
	if cfg.Name != AppName || cfg.OutputFilename != AppName {
		t.Errorf("wails.json name=%q outputfilename=%q, want %q", cfg.Name, cfg.OutputFilename, AppName)
	}
}

// TestDisclaimerSaysUnofficial guards the legally important wording against accidental edits.
func TestDisclaimerSaysUnofficial(t *testing.T) {
	for _, want := range []string{"Unofficial", "Not affiliated", "University of Utah", "ESPN"} {
		if !strings.Contains(Disclaimer, want) {
			t.Errorf("Disclaimer is missing %q", want)
		}
	}
}
