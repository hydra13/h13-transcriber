package paths

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestForBaseReturnsDistinctAppDirs(t *testing.T) {
	base := t.TempDir()

	dirs := ForBase(base)

	if dirs.Models == "" || dirs.Sessions == "" {
		t.Fatalf("models and sessions dirs should be non-empty: %#v", dirs)
	}
	if dirs.Models == dirs.Sessions {
		t.Fatalf("models and sessions dirs should differ: %#v", dirs)
	}
	if !strings.Contains(dirs.Models, "H13Transcriber") || !strings.Contains(dirs.Sessions, "H13Transcriber") {
		t.Fatalf("dirs should include app name: %#v", dirs)
	}
}

func TestForBaseReturnsExactSubpaths(t *testing.T) {
	base := t.TempDir()

	dirs := ForBase(base)

	app := filepath.Join(base, "H13Transcriber")
	if dirs.Base != app {
		t.Fatalf("Base = %q, want %q", dirs.Base, app)
	}
	if dirs.Models != filepath.Join(app, "models") {
		t.Fatalf("Models = %q, want %q", dirs.Models, filepath.Join(app, "models"))
	}
	if dirs.Sessions != filepath.Join(app, "sessions") {
		t.Fatalf("Sessions = %q, want %q", dirs.Sessions, filepath.Join(app, "sessions"))
	}
}
