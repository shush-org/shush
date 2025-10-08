package storage

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

var keyringService = "shush"
var keyringProbeKey = "__shush_keyring_probe_key__"

var ErrNoKeyringBackend = errors.New("no os keyring backend available")

type KeyringStorage struct {
	service string
}

func (kr *KeyringStorage) Save(key string, data []byte) error {
	return keyring.Set(kr.service, key, string(data))
}

func (kr *KeyringStorage) Load(key string) ([]byte, error) {
	data, err := keyring.Get(kr.service, key)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return nil, fmt.Errorf("key not found: %w", err)
		}
		return nil, fmt.Errorf("get key from keyring: %w", err)
	}
	return []byte(data), nil
}

func (kr *KeyringStorage) Delete(key string) error {
	if err := keyring.Delete(kr.service, key); err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return fmt.Errorf("key not found: %w", err)
		}
		return fmt.Errorf("delete key from keyring: %w", err)
	}
	return nil
}

func NewKeyringStorage() (*KeyringStorage, error) {
	// Test if the keyring exists by trying to read a non-existent probe key.
	// If Get returns ErrNotFound (or no error) the keyring backend exists.
	// If it returns ErrUnsupportedPlatform or another error, treat it as unavailable.
	if _, err := keyring.Get(keyringService, keyringProbeKey); err != nil {
		if errors.Is(err, keyring.ErrUnsupportedPlatform) {
			// Keyring backend is unavailable
			return nil, ErrNoKeyringBackend
		} else if !errors.Is(err, keyring.ErrNotFound) {
			// Some other error occurred
			return nil, err
		}
	}
	return &KeyringStorage{
		service: keyringService,
	}, nil
}

