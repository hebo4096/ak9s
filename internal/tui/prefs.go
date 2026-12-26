package tui

import (
	"os"
	"path/filepath"
	"strings"
)

func lastSeenReleasePath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "ak9s", "last_seen_release")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "ak9s", "last_seen_release")
}

func readLastSeenRelease() string {
	path := lastSeenReleasePath()
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func writeLastSeenRelease(tag string) error {
	path := lastSeenReleasePath()
	if path == "" || tag == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(tag+"\n"), 0o644)
}
