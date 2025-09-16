package app

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"log/slog"

	"github.com/fsnotify/fsnotify"
	"github.com/pelletier/go-toml"
)

var (
	instance *Config
	mu       sync.RWMutex
)

type Environment string
type SessionMode string

const (
	DevelopmentEnvironment Environment = "development"
	StagingEnvironment     Environment = "staging"
	ProductionEnvironment  Environment = "production"

	SessionModeFile SessionMode = "file"
)

type Config struct {
	Environment Environment    `toml:"environment"`
	Database    DatabaseConfig `toml:"database"`
	Server      ServerConfig   `toml:"server"`
	Frontend    FrontendConfig `toml:"frontend"`
}

type DatabaseConfig struct {
	Directory string `toml:"directory"`
	Name      string `toml:"name"`
}

type ServerConfig struct {
	Address              string      `toml:"address"`
	Host                 string      `toml:"host"`
	SessionMode          SessionMode `toml:"session_mode"`
	SessionDirectory     string      `toml:"session_directory"`
	CertificateDirectory string      `toml:"certificate_directory"`
}

type FrontendConfig struct {
	IndexHtmlPath    string `toml:"index_html_path"`
	ViteDevServerURL string `toml:"vite_dev_server_url"`
}

// Default configuration
func defaultConfiguration() *Config {
	return &Config{
		Environment: DevelopmentEnvironment,
		Frontend: FrontendConfig{
			IndexHtmlPath:    "./web/dist/index.html",
			ViteDevServerURL: "http://localhost:5173",
		},
		Database: DatabaseConfig{
			Directory: "./data",
		},
		Server: ServerConfig{
			Address:              ":11111",
			SessionMode:          SessionModeFile,
			SessionDirectory:     "./data/sessions",
			CertificateDirectory: "./data/certs",
		},
	}
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == DevelopmentEnvironment
}

// Load configuration from file or create default (singleton)
func LoadConfiguration(configPath string) (*Config, error) {
	mu.Lock()
	defer mu.Unlock()

	if instance != nil {
		return instance, nil
	}

	var err error
	instance, err = loadConfiguration(configPath)
	return instance, err
}

// Reload forces a reload of the configuration from the specified path
func ReloadConfiguration(configPath string) (*Config, error) {
	mu.Lock()
	defer mu.Unlock()

	var err error
	instance, err = loadConfiguration(configPath)
	return instance, err
}

// Get returns the singleton instance. Load must be called first.
func GetConfiguration() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return instance
}

// loadConfig is the internal function that actually loads the config
func loadConfiguration(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "config.toml"
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Create default config
		cfg := defaultConfiguration()
		if err := saveConfiguration(cfg, configPath); err != nil {
			return nil, err
		}
		return cfg, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Ensure directories exist
	os.MkdirAll(filepath.Dir(cfg.Database.Directory), 0755)
	os.MkdirAll(filepath.Dir(cfg.Server.CertificateDirectory), 0755)

	// Validate that the frontend index file exists
	if _, err := os.Stat(cfg.Frontend.IndexHtmlPath); os.IsNotExist(err) {
		slog.Warn("[Config] Frontend index HTML file does not exist", "path", cfg.Frontend.IndexHtmlPath)
	}

	// Validate session directory
	if cfg.Server.SessionMode == SessionModeFile {
		if cfg.Server.SessionDirectory == "" {
			cfg.Server.SessionDirectory = "./data/sessions"
		}

		if err := os.MkdirAll(cfg.Server.SessionDirectory, 0755); err != nil {
			slog.Warn("[Config] Could not create session directory", "path", cfg.Server.SessionDirectory, "error", err.Error())
		}
	}

	return &cfg, nil
}

func saveConfiguration(cfg *Config, path string) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func StartConfigurationHotReloadingWatcher(ctx context.Context, configPath string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return err
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	dir := filepath.Dir(absPath)
	fileBase := filepath.Base(absPath)
	if err := watcher.Add(dir); err != nil {
		return err
	}

	slog.Info("[Config][HotReload] Watching configuration for changes...", "path", absPath)

	const debounceDelay = 500 * time.Millisecond
	var debounce *time.Timer
	reloadFn := func() {
		if _, err := ReloadConfiguration(absPath); err != nil {
			slog.Error("[Config][HotReload] Failed to reload configuration", "error", err)
			return
		}

		slog.Info("[Config][HotReload] Configuration reloaded", "path", absPath)
	}

	for {
		select {
		case <-ctx.Done():
			if debounce != nil {
				debounce.Stop()
			}
			slog.Info("[Config][HotReload] Context canceled; stopping watcher")
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if filepath.Base(event.Name) != fileBase {
				continue
			}
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) != 0 {
				if debounce != nil {
					debounce.Stop()
				}
				debounce = time.AfterFunc(debounceDelay, reloadFn)
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			slog.Error("[Config][HotReload] Watcher error", "error", err)
		}
	}
}
