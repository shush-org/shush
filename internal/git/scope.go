package git

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/patchware-org/shush/internal/crypto"
)

var SHUSH_HEAD plumbing.ReferenceName = "SHUSH_HEAD"
var refScopePrefix = "refs/heads/shush/"
var ScopeKeyPathDir = ".git/scopes"

var ErrScopeNameEmpty = errors.New("scope name cannot be empty")

func EncryptWithScope(repo *git.Repository, scopeRefName plumbing.ReferenceName, fileContents []byte, relPath string) ([]byte, error) {
	keyPair, err := crypto.LoadKeyPair()
	if err != nil {
		return nil, fmt.Errorf("error loading key pair: %w", err)
	}

	scopeKey, err := OpenScopeKey(repo, scopeRefName.Short())
	if err != nil {
		return nil, fmt.Errorf("error decoding scope key: %w", err)
	}

	encFileContents, err := crypto.EncryptSecret(fileContents, scopeKey, keyPair.PrivateKey, relPath, scopeRefName.Short())
	if err != nil {
		return nil, fmt.Errorf("error encrypting file contents: %w", err)
	}

	return encFileContents, nil
}

// CreateScope creates a new scope branch and generates a new scope key for it.
func CreateScope(repo *git.Repository, scopeID string) (*plumbing.Reference, error) {
	if scopeID == "" {
		return nil, ErrScopeNameEmpty
	}

	refName := NewScopeReferenceName(scopeID)

	// Create an orphan commit on the new branch with no files
	ref := plumbing.NewHashReference(refName, plumbing.ZeroHash)
	if err := repo.Storer.SetReference(ref); err != nil {
		return nil, fmt.Errorf("set branch ref: %w", err)
	}

	// Generate a new scope key and save it to the scope keys directory
	scopeKey, err := crypto.NewScopeKey()
	if err != nil {
		return nil, fmt.Errorf("generate scope key: %w", err)
	}

	projectDir, err := GetRootDir(repo)
	if err != nil {
		return nil, fmt.Errorf("get project dir: %w", err)
	}

	scopeFilePath, err := ValidScopeKeyPath(projectDir, refName.Short(), false)
	if err != nil {
		return nil, fmt.Errorf("check scope file path: %w", err)
	}

	encodedKey := base64.StdEncoding.EncodeToString(scopeKey[:])
	if err := os.WriteFile(scopeFilePath, []byte(encodedKey), 0o600); err != nil {
		return nil, fmt.Errorf("write scope key file: %w", err)
	}

	return ref, nil
}

// NewScopeReferenceName returns a reference name describing a scope
// based on its short name and the remote name.
func NewScopeReferenceName(name string) plumbing.ReferenceName {
	return plumbing.ReferenceName(refScopePrefix + name)
}

func OpenScopeKey(repo *git.Repository, scopeID string) ([]byte, error) {
	projectDir, err := GetRootDir(repo)
	if err != nil {
		return nil, fmt.Errorf("error getting project dir: %w", err)
	}

	scopeKeyPath, err := ValidScopeKeyPath(projectDir, scopeID, true)
	if err != nil {
		return nil, fmt.Errorf("error validating scope path: %w", err)
	}

	scopeKeyB64, err := os.ReadFile(scopeKeyPath)
	if err != nil {
		return nil, fmt.Errorf("error reading scope key file: %w", err)
	}

	scopeKey, err := base64.StdEncoding.DecodeString(string(scopeKeyB64))
	if err != nil {
		return nil, fmt.Errorf("error decoding scope key: %w", err)
	}
	return scopeKey, nil
}

// ValidScopeKeyPath checks if the scope key file path is valid.
func ValidScopeKeyPath(projectDir, scopeID string, exists bool) (string, error) {
	scopeFilePath := fmt.Sprintf("%s/%s/%s", projectDir, ScopeKeyPathDir, scopeID)

	if !exists {
		if _, err := os.Stat(scopeFilePath); err == nil {
			return "", fmt.Errorf("scope %s already exists", scopeID)
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("check scope file: %w", err)
		}
	}

	return scopeFilePath, nil
}
