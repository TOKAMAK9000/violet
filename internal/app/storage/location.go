package storage

import (
	"errors"
	"os"
	"path/filepath"
)

// FolderName is Violet's application data folder name on goos.
func FolderName(goos string) string {
	if goos == "linux" {
		return "violet"
	}
	return "Violet"
}

// HomeVariable names the environment variable that selects a workspace folder
// or relocates app data for development and tests.
const HomeVariable = "VIOLET_HOME"

// XDGDataHome returns the user's XDG data directory on Linux.
func XDGDataHome() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Clean(dir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("storage: home folder not found")
	}
	return filepath.Join(home, ".local", "share"), nil
}
