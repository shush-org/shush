package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/patchware-org/shush/internal/config"
)

type FileSystemStorage struct {
	baseDir string
}

func (fs *FileSystemStorage) Save(key string, data []byte) error {
	filePath := filepath.Join(fs.baseDir, key)
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	return os.WriteFile(filePath, data, 0600)
}

func (fs *FileSystemStorage) Load(key string) ([]byte, error) {
	filePath := filepath.Join(fs.baseDir, key)
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("key not found: %w", err)
		}
		return nil, fmt.Errorf("read key file: %w", err)
	}
	return data, nil
}

func (fs *FileSystemStorage) Delete(key string) error {
	filePath := filepath.Join(fs.baseDir, key)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("key not found: %w", err)
		}
		return fmt.Errorf("delete key file: %w", err)
	}
	return nil
}

func NewFileSystemStorage() (*FileSystemStorage, error) {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return nil, fmt.Errorf("error loading global config: %w", err)
	}

	baseDir := cfg.Storage.FileSystem.Path
	if baseDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get user home dir: %w", err)
		}
		baseDir = filepath.Join(homeDir, ".shush", "storage")
	}
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	return &FileSystemStorage{
		baseDir: baseDir,
	}, nil
}
