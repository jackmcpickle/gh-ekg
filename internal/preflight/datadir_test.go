package preflight

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDataDir_XDGSet(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-test")
	dir, err := ResolveDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != "/tmp/xdg-test/gh-ekg" {
		t.Errorf("got %q, want /tmp/xdg-test/gh-ekg", dir)
	}
}

func TestResolveDataDir_XDGUnset(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	dir, err := ResolveDataDir()
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".local", "share", "gh-ekg")
	if dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
}

func TestDBPath(t *testing.T) {
	got := DBPath("/data/gh-ekg", "owner", "repo")
	if got != "/data/gh-ekg/owner-repo.db" {
		t.Errorf("got %q", got)
	}
}
