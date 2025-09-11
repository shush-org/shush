package git

import (
	"fmt"

	"github.com/go-git/go-git/v5"
)

// GetRootDir returns the root directory of the given repository
func GetRootDir(repo *git.Repository) (string, error) {
	// Ensure scope key directory exists
	wt, err := repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("get worktree: %w", err)
	}

	projectDir := wt.Filesystem.Root()
	return projectDir, nil
}
