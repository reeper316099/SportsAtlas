package prefs

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRoundTrip checks saving, loading and falling back on bad input.
func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "window.json")
	fallback := Window{Width: DefaultWidth, Height: DefaultHeight}
	if got := Load(path); got != fallback {
		t.Fatalf("missing file gave %+v", got)
	}
	want := Window{Width: 1500, Height: 900}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, Window{Width: 10, Height: 10}); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if err := os.WriteFile(path, []byte("nonsense"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != fallback {
		t.Fatalf("corrupt file gave %+v", got)
	}
}
