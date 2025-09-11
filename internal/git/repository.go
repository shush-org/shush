package git

import (
	"errors"
	"fmt"
	"os"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

var ErrShushAlreadyInitialized = errors.New("shush project already initialized")

func Init(projectDir, initialScope string) error {
	repo, err := git.PlainOpen(projectDir)
	if err != nil {
		if errors.Is(err, git.ErrRepositoryNotExists) {
			// Ensure project directory exists
			if err := os.MkdirAll(projectDir, 0o755); err != nil {
				return fmt.Errorf("create project dir: %w", err)
			}
			// Init a new git repository
			repo, err = git.PlainInit(projectDir, false)
			if err != nil {
				return fmt.Errorf("init git repo: %w", err)
			}
		} else {
			return fmt.Errorf("open git repo: %w", err)
		}
	}

	scopeDir := fmt.Sprintf("%s/%s", projectDir, ScopeKeyPathDir)
	if err := os.MkdirAll(scopeDir, 0o700); err != nil {
		return fmt.Errorf("create scopes dir: %w", err)
	}

	ref, err := CreateScope(repo, initialScope)
	if err != nil {
		return fmt.Errorf("create initial scope: %w", err)
	}

	if err := CreateShushHead(repo, ref); err != nil {
		return fmt.Errorf("create .git/%s reference file: %w", SHUSH_HEAD, err)
	}

	fmt.Printf("Created scope %s\n", ref.String())
	return nil
}

func CreateShushHead(repo *git.Repository, currentRef *plumbing.Reference) error {
	if _, err := OpenShushHead(repo); err == nil {
		return ErrShushAlreadyInitialized
	}
	ref := plumbing.NewSymbolicReference(SHUSH_HEAD, currentRef.Name())
	return repo.Storer.SetReference(ref)
}

func OpenShushHead(repo *git.Repository) (*plumbing.Reference, error) {
	return repo.Reference(SHUSH_HEAD, true)
}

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
