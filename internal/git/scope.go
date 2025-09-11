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
