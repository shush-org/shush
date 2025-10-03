package storage

import "fmt"

var (
	FILE_SYSTEM_STORAGE = "file_system"
	KEYRING_STORAGE     = "keyring"
)


type Storage interface {
	Save(key string, data []byte) error
	Load(key string) ([]byte, error)
	Delete(key string) error
}

func NewStorage() (Storage, error) {
	// just use filesystem for now
	backend := FILE_SYSTEM_STORAGE

	switch backend {
	case FILE_SYSTEM_STORAGE:
		return NewFileSystemStorage()
	case KEYRING_STORAGE:
		keyringStorage, err := NewKeyringStorage()
		if err == nil {
			return keyringStorage, nil
		}
		if err != ErrNoKeyringBackend {
			return nil, fmt.Errorf("error initializing keyring storage: %w", err)
		}
		fileSystemStorage, err := NewFileSystemStorage()
		if err != nil {
			return nil, fmt.Errorf("error initializing file system storage: %w", err)
		}
		return fileSystemStorage, nil
	default:
		return nil, fmt.Errorf("unknown storage backend: %s", backend)
	}
}
