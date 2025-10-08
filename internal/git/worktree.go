package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/format/index"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/patchware-org/shush/internal/config"
)

// Add stages files into the real repo index as if `git add` was run
// on the tree of the given branch. It does NOT move HEAD or create a commit.
func Add(paths ...string) error {
	rootDir, err := config.GetRootDir(nil)
	if err != nil {
		return fmt.Errorf("get root dir: %w", err)
	}

	repo, err := git.PlainOpen(rootDir)
	if err != nil {
		return fmt.Errorf("open repo: %w", err)
	}

	// Ensure branch exists and load the branch commit & tree
	scopeRef, err := OpenShushHead(repo)
	if err != nil {
		return fmt.Errorf("get current scope: %w", err)
	}

	commitObj, err := repo.CommitObject(scopeRef.Hash())
	if err != nil {
		return fmt.Errorf("get commit %s: %w", scopeRef.Hash(), err)
	}

	tree, err := commitObj.Tree()
	if err != nil {
		return fmt.Errorf("get tree: %w", err)
	}

	// Load current index
	idx, err := repo.Storer.Index()
	if err != nil {
		return fmt.Errorf("load index: %w", err)
	}

	// Reset index to the branch's tree state
	idx.Entries = nil
	err = tree.Files().ForEach(func(f *object.File) error {
		ent := idx.Add(f.Name)
		ent.Hash = f.Blob.Hash
		ent.Mode = f.Mode
		if f.Blob.Size > (1<<32 - 1) {
			ent.Size = uint32(1<<32 - 1)
		} else {
			ent.Size = uint32(f.Blob.Size)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("populate index from tree: %w", err)
	}

	// For each file to be staged: create a blob object (like git add does) and
	// update/add the entry in the index to reference the blob hash.
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("path does not exist: %s\n", path)
			}
			fmt.Printf("error stating path %s: %v\n", path, err)
		}
		if info.IsDir() {
			AddDirectoryToIndex(repo, scopeRef.Name(), idx, path)
		} else {
			AddFileEncryptedToIndex(repo, scopeRef.Name(), idx, path)
		}
	}

	// Index consumer expects entries sorted by name then stage. Sort them so encoding later will be valid.
	sort.Slice(idx.Entries, func(i, j int) bool {
		ni := []byte(idx.Entries[i].Name)
		nj := []byte(idx.Entries[j].Name)
		c := bytes.Compare(ni, nj)
		if c == 0 {
			return idx.Entries[i].Stage < idx.Entries[j].Stage
		}
		return c < 0
	})

	// Write index back to disk (this updates .git/index)
	if err := repo.Storer.SetIndex(idx); err != nil {
		return fmt.Errorf("write index: %w", err)
	}

	return nil
}

// AddFileEncryptedToIndex reads the file, encrypts it with the scope key,
// creates a blob object in the git object DB, and adds/updates the index entry
// for the file to point to the new blob hash.
func AddFileEncryptedToIndex(repo *git.Repository, scopeRefName plumbing.ReferenceName, idx *index.Index, file string) error {
	contents, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read file %s: %w", file, err)
	}

	encryptedContents, err := EncryptWithScope(repo, scopeRefName, contents, file)
	if err != nil {
		return fmt.Errorf("error reading file %s: %v", file, err)
	}

	// Create blob object and write to object DB
	blob := &plumbing.MemoryObject{}
	blob.SetType(plumbing.BlobObject)
	blob.SetSize(int64(len(encryptedContents)))
	if _, err := blob.Write(encryptedContents); err != nil {
		return fmt.Errorf("write blob content: %w", err)
	}

	h, err := repo.Storer.SetEncodedObject(blob)
	if err != nil {
		return fmt.Errorf("store blob: %w", err)
	}

	ent, err := idx.Entry(file)
	if ent == nil || errors.Is(err, index.ErrEntryNotFound) {
		ent = idx.Add(file)
	} else if err != nil {
		return fmt.Errorf("get index entry for %s: %w", file, err)
	}
	ent.Hash = h
	ent.Mode = filemode.Regular
	if len(encryptedContents) > (1<<32 - 1) {
		ent.Size = uint32(1<<32 - 1)
	} else {
		ent.Size = uint32(len(encryptedContents))
	}
	// TODO: set "intent to add" or other flags if needed (index.Entry has flags, stage, ...)
	// ent.Stage = index.Stage(0) // default stage 0; leave times as zero
	return nil
}

// AddDirectoryToIndex recursively adds all files in the directory to the index.
func AddDirectoryToIndex(repo *git.Repository, scopeRefName plumbing.ReferenceName, idx *index.Index, dir string) error {
	absPath, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("error getting absolute path: %v", err)
	}

	err = filepath.Walk(absPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("error walking path %s: %v", path, err)
		}
		if info.IsDir() {
			return nil
		}
		return AddFileEncryptedToIndex(repo, scopeRefName, idx, path)
	})

	return err
}
