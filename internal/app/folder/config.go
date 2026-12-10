package folder

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

const (
	configFileName      = "violet.json"
	DefaultSidebarWidth = float32(248)
	MinSidebarWidth     = float32(180)
	MaxSidebarWidth     = float32(420)
	DefaultBgOpacity    = float32(0.22)
)

// BackgroundConfig controls the terminal-style editor background image.
type BackgroundConfig struct {
	Path    string  `json:"path,omitempty"`
	Opacity float32 `json:"opacity,omitempty"` // 0.05 .. 0.85 image visibility behind prose
}

// FolderSession remembers open files and expanded folders for one workspace root.
type FolderSession struct {
	OpenFiles  []string `json:"openFiles,omitempty"`
	ActiveFile string   `json:"activeFile,omitempty"`
	Expanded   []string `json:"expanded,omitempty"`
}

// AppConfig is Violet's user-level state saved in <userData>/violet.json.
// Nothing is ever written into the user's Markdown folder unless they edit a file.
type AppConfig struct {
	Version       int                      `json:"version"`
	LastFolder    string                   `json:"lastFolder,omitempty"`
	RecentFolders []string                 `json:"recentFolders,omitempty"`
	SidebarOpen   bool                     `json:"sidebarOpen"`
	SidebarWidth  float32                  `json:"sidebarWidth,omitempty"`
	Background    BackgroundConfig         `json:"background,omitempty"`
	Sessions      map[string]FolderSession `json:"sessions,omitempty"`
	SettingsJSON  json.RawMessage          `json:"settings,omitempty"`
}

// DefaultConfig returns sensible initial preferences.
func DefaultConfig() AppConfig {
	return AppConfig{
		Version:      1,
		SidebarOpen:  true,
		SidebarWidth: DefaultSidebarWidth,
		Background:   BackgroundConfig{Opacity: DefaultBgOpacity},
		Sessions:     map[string]FolderSession{},
	}
}

// LoadConfig reads AppConfig from userDataDir/violet.json.
func LoadConfig(userDataDir string) (AppConfig, error) {
	cfg := DefaultConfig()
	if userDataDir == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(filepath.Join(userDataDir, configFileName))
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}
	if cfg.SidebarWidth < MinSidebarWidth || cfg.SidebarWidth > MaxSidebarWidth {
		cfg.SidebarWidth = DefaultSidebarWidth
	}
	if cfg.Background.Opacity <= 0 || cfg.Background.Opacity > 0.9 {
		cfg.Background.Opacity = DefaultBgOpacity
	}
	if cfg.Sessions == nil {
		cfg.Sessions = map[string]FolderSession{}
	}
	return cfg, nil
}

// SaveConfig atomically persists cfg into userDataDir/violet.json.
func SaveConfig(userDataDir string, cfg AppConfig) error {
	if userDataDir == "" {
		return nil
	}
	if err := os.MkdirAll(userDataDir, 0o755); err != nil {
		return err
	}
	cfg.Version = 1
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeBytesAtomic(filepath.Join(userDataDir, configFileName), append(data, '\n'))
}

// RememberFolder updates LastFolder and moves root to the front of RecentFolders.
func (c *AppConfig) RememberFolder(root string) {
	clean := filepath.Clean(root)
	c.LastFolder = clean
	c.RecentFolders = slices.DeleteFunc(c.RecentFolders, func(p string) bool {
		return filepath.Clean(p) == clean
	})
	c.RecentFolders = append([]string{clean}, c.RecentFolders...)
	if len(c.RecentFolders) > 10 {
		c.RecentFolders = c.RecentFolders[:10]
	}
}
