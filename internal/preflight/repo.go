package preflight

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// ParseRemoteURL parses a GitHub remote URL (SSH or HTTPS) and returns owner and repo.
// Supported formats:
//   - git@github.com:owner/repo.git
//   - https://github.com/owner/repo.git
//   - ssh://git@github.com:22/owner/repo.git
func ParseRemoteURL(rawURL string) (owner, repo string, err error) {
	if rawURL == "" {
		return "", "", errors.New("empty URL")
	}

	var path string

	switch {
	case strings.HasPrefix(rawURL, "git@"):
		// SCP-style SSH: git@github.com:owner/repo.git
		// Must be github.com
		if !strings.HasPrefix(rawURL, "git@github.com:") {
			return "", "", fmt.Errorf("not a github.com URL: %q", rawURL)
		}
		path = strings.TrimPrefix(rawURL, "git@github.com:")

	case strings.HasPrefix(rawURL, "ssh://") || strings.HasPrefix(rawURL, "https://"):
		// Standard URL schemes
		u, parseErr := url.Parse(rawURL)
		if parseErr != nil {
			return "", "", fmt.Errorf("parse URL: %w", parseErr)
		}
		if u.Hostname() != "github.com" {
			return "", "", fmt.Errorf("not a github.com URL: %q", rawURL)
		}
		path = strings.TrimPrefix(u.Path, "/")

	default:
		return "", "", fmt.Errorf("unrecognised URL format: %q", rawURL)
	}

	// Normalise: strip trailing slash, strip .git suffix
	path = strings.TrimSuffix(strings.TrimRight(path, "/"), ".git")

	parts := strings.SplitN(path, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("cannot extract owner/repo from %q", rawURL)
	}

	return parts[0], parts[1], nil
}

// DetectRepo returns (owner, repo) either from an explicit "owner/repo" flag
// or by reading the git remote URL of the current working directory.
func DetectRepo(repoFlag string) (owner, repo string, err error) {
	if repoFlag != "" {
		parts := strings.SplitN(repoFlag, "/", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "", fmt.Errorf("repo flag must be owner/repo, got %q", repoFlag)
		}
		return parts[0], parts[1], nil
	}

	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return "", "", fmt.Errorf("git remote get-url origin: %w", err)
	}

	return ParseRemoteURL(strings.TrimSpace(string(out)))
}
