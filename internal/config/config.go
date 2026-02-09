package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Config holds application-level settings.
type Config struct {
	mu sync.RWMutex

	// UI settings
	Theme        string `json:"theme"`          // "light", "dark", "nord", "dracula", "solarized"
	FontSize     int    `json:"font_size"`       // 12-18
	CompactMode  bool   `json:"compact_mode"`    // tighter spacing in mail list

	// Sync settings
	SyncInterval int  `json:"sync_interval"` // minutes, 0 = manual only
	EnableIDLE   bool `json:"enable_idle"`   // IMAP IDLE for real-time push
	MaxSyncDays  int  `json:"max_sync_days"` // how many days back to sync

	// Security
	AutoLockMinutes int `json:"auto_lock_minutes"` // auto-lock after inactivity, 0 = disabled

	// General
	NotifyNewMail   bool `json:"notify_new_mail"`
	DownloadOnOpen  bool `json:"download_on_open"`  // download full message on open
	DefaultPageSize int  `json:"default_page_size"` // emails per page
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Theme:           "dark",
		FontSize:        14,
		CompactMode:     false,
		SyncInterval:    5,
		EnableIDLE:      true,
		MaxSyncDays:     30,
		AutoLockMinutes: 15,
		NotifyNewMail:   true,
		DownloadOnOpen:  true,
		DefaultPageSize: 50,
	}
}

// DataDir returns the application data directory.
func DataDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	dir := filepath.Join(appData, "Mailo")
	return dir, os.MkdirAll(dir, 0700)
}

// configPath returns the path to the config JSON file.
func configPath() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config from disk or returns defaults.
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return DefaultConfig(), nil
	}
	return cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

// Update applies changes from a partial config map.
func (c *Config) Update(updates map[string]interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if v, ok := updates["theme"].(string); ok {
		c.Theme = v
	}
	if v, ok := updates["font_size"].(float64); ok {
		c.FontSize = int(v)
	}
	if v, ok := updates["compact_mode"].(bool); ok {
		c.CompactMode = v
	}
	if v, ok := updates["sync_interval"].(float64); ok {
		c.SyncInterval = int(v)
	}
	if v, ok := updates["enable_idle"].(bool); ok {
		c.EnableIDLE = v
	}
	if v, ok := updates["max_sync_days"].(float64); ok {
		c.MaxSyncDays = int(v)
	}
	if v, ok := updates["auto_lock_minutes"].(float64); ok {
		c.AutoLockMinutes = int(v)
	}
	if v, ok := updates["notify_new_mail"].(bool); ok {
		c.NotifyNewMail = v
	}
	if v, ok := updates["download_on_open"].(bool); ok {
		c.DownloadOnOpen = v
	}
	if v, ok := updates["default_page_size"].(float64); ok {
		c.DefaultPageSize = int(v)
	}
}

// Get returns a copy of the config for JSON serialization (without the mutex).
func (c *Config) Get() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return map[string]interface{}{
		"theme":            c.Theme,
		"font_size":        c.FontSize,
		"compact_mode":     c.CompactMode,
		"sync_interval":    c.SyncInterval,
		"enable_idle":      c.EnableIDLE,
		"max_sync_days":    c.MaxSyncDays,
		"auto_lock_minutes": c.AutoLockMinutes,
		"notify_new_mail":  c.NotifyNewMail,
		"download_on_open": c.DownloadOnOpen,
		"default_page_size": c.DefaultPageSize,
	}
}
