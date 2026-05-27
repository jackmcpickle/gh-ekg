package preflight

import (
	"os"
	"path/filepath"
)

func ResolveDataDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "gh-ekg"), nil
}

func DBPath(dataDir, owner, repo string) string {
	return filepath.Join(dataDir, owner+"-"+repo+".db")
}
