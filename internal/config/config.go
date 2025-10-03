package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"gopkg.in/ini.v1"
)

// Config represents the main shush configuration
type Config struct {
	Version string             `ini:"version"`
	Storage StorageConfig      `ini:"storage"`
}

type StorageConfig struct {
	Backend string `ini:"backend"`

	FileSystem struct {
		Path string `ini:"path"`
	} `ini:"filesystem,omitempty"`

	Keyring struct {
		Service string `ini:"service"`
	} `ini:"keyring,omitempty"`
}


// Configuration constants for file system footprint
const (
	GLOBAL_CONFIG_ENV = "SHUSH_CONFIG_DIR"
	GLOBAL_CONFIG_DIR = "shush"
	LOCAL_CONFIG_DIR  = ".shush"
	CONFIG_FILE       = "config"
)

// GetRootDir returns the root directory of the current repository
func GetRootDir(repo *git.Repository) (string, error) {
	if repo == nil {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to get current working directory: %w", err)
		}

		repo, err = git.PlainOpenWithOptions(cwd, &git.PlainOpenOptions{
			DetectDotGit: true,
		})
		if err != nil {
			return "", fmt.Errorf("failed to open git repository: %w", err)
		}
	}
	// Ensure scope key directory exists
	wt, err := repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("get worktree: %w", err)
	}

	projectDir := wt.Filesystem.Root()
	return projectDir, nil
}

func globalConfigPath(exists bool) (string, error) {
	confDir := os.Getenv(GLOBAL_CONFIG_ENV)
	if confDir == "" {
		var err error
		confDir, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user config directory: %w", err)
		}
	}
	configPath := filepath.Join(confDir, GLOBAL_CONFIG_DIR, CONFIG_FILE)
	if exists {
		err := ensureExists(configPath)
		if err != nil {
			return "", err
		}
	}

	return configPath, nil
}

func localConfigPath(exists bool) (string, error) {
	rootDir, err := GetRootDir(nil)
	if err != nil {
		return "", fmt.Errorf("get git root dir: %w", err)
	}

	configPath := filepath.Join(rootDir, LOCAL_CONFIG_DIR, CONFIG_FILE)

	if exists {
		err := ensureExists(configPath)
		if err != nil {
			return "", err
		}
	}

	return configPath, nil
}

func NewConfig() Config {
	var cfg Config

	// TODO: set all the configuration defaults
	return cfg
}

func SaveConfig(configPath string, cfg Config) error {
	err := ensureExists(configPath)
	if err != nil {
		return fmt.Errorf("ensure config exists: %w", err)
	}
	f := ini.Empty()
	if err := f.ReflectFrom(&cfg); err != nil {
		return fmt.Errorf("reflect config: %w", err)
	}
	// TODO: error handling for empty fields
	return f.SaveTo(configPath)
}

// LoadConfig returns the shush configuration
func LoadConfig(configPath string) (Config, error) {
	f, err := ini.LoadSources(ini.LoadOptions{Insensitive: true}, configPath)
	if err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}

	var cfg Config
	err = f.MapTo(&cfg)
	if err != nil {
		return Config{}, fmt.Errorf("map config: %w", err)
	}

	// TODO: error handling for missing/invalid fields
	return cfg, nil
}

func LoadGlobalConfig() (Config, error) {
	configPath, err := globalConfigPath(true)
	if err != nil {
		return Config{}, fmt.Errorf("failed to get global config path: %w", err)
	}
	cfg, err := LoadConfig(configPath)
	if err != nil {
		cfg = NewConfig()
		if err := SaveConfig(configPath, cfg); err != nil {
			return Config{}, fmt.Errorf("failed to save new config: %w", err)
		}
	}
	return cfg, nil
}

func LoadLocalConfig(exists bool) (Config, error) {
	configPath, err := localConfigPath(exists)
	if err != nil {
		return Config{}, fmt.Errorf("failed to get local config path: %w", err)
	}

	var cfg Config
	if configPath != "" {
		cfg, err = LoadConfig(configPath)
		if err != nil {
			return Config{}, fmt.Errorf("failed to load local config: %w", err)
		}
	} else if exists {
		cfg, err = LoadGlobalConfig()
		if err != nil {
			return Config{}, fmt.Errorf("failed to copy global config: %w", err)
		}
		if err := SaveConfig(configPath, cfg); err != nil {
			return Config{}, fmt.Errorf("failed to save new local config: %w", err)
		}
	}
	return cfg, nil
}

func ensureExists(configPath string) error {
	_, err := os.Stat(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
				return fmt.Errorf("create config dir: %w", err)
			}
			if file, err := os.Create(configPath); err != nil {
				return fmt.Errorf("create config file: %w", err)
			} else {
				defer file.Close()
			}
		} else {
			return fmt.Errorf("check config file: %w", err)
		}
	}
	return nil
}
