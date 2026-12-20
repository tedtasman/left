package repository

import (
	"crypto/sha1"
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const INDEX_FILE_LOCATION = ".left/index"

type Index struct {
	Tracked      map[string]*Entry
	Noncompliant map[string]*Entry
	RootPath     string
	root         *os.Root
	file         *os.File
	isOpen       bool
}

func findRoot(cwd string) (string, error) {
	info, err := os.Stat(filepath.Join(cwd, ".left"))
	// Keep searching on not exist error
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil { // propagate other errors
			return "", err
		} else if info.IsDir() { // ignore files named .left
			// base case 1
			return cwd, nil
		}
	}
	// reduce
	parent := filepath.Dir(cwd)
	if parent == cwd {
		// base case 2
		return "", fmt.Errorf("fatal: not a left repository (or any of the parent directories)")
	}
	return findRoot(parent)
}

// Creates a new index at .left/index and commits it to disk
// if there is already an existing index, returns nil, nil
// otherwise returns the created index
func CreateIndex(rootPath string) (*Index, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, err
	}

	// check if index already exists
	_, err = root.Lstat(INDEX_FILE_LOCATION)
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return nil, err
		}
		return nil, nil
	}

	// create the file
	f, err := root.OpenFile(INDEX_FILE_LOCATION, os.O_CREATE|os.O_RDONLY, 0o644)
	if err != nil {
		return nil, err
	}

	idx := &Index{
		RootPath:     rootPath,
		file:         f,
		root:         root,
		isOpen:       true,
		Tracked:      map[string]*Entry{},
		Noncompliant: map[string]*Entry{},
	}
	return idx, idx.Commit()
}

// Loads the index for the left repository
func LoadIndex(cwd string) (*Index, error) {
	rootPath, err := findRoot(cwd)
	if err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, err
	}

	f, err := root.Open(INDEX_FILE_LOCATION)
	if err != nil {
		return nil, err
	}

	idx := &Index{}
	err = gob.NewDecoder(f).Decode(idx)
	if err != nil {
		return nil, err
	}
	idx.file = f
	idx.root = root
	idx.isOpen = true
	return idx, nil
}

// deletes a file from the tracked and noncompliant indexes
func (idx *Index) removeFile(path string) {
	delete(idx.Noncompliant, path)
	delete(idx.Tracked, path)
}

// Writes the in-memory index back to disk
func (idx *Index) Commit() error {
	if !idx.isOpen {
		return fmt.Errorf("cannot commit to already closed index")
	}
	tmp := INDEX_FILE_LOCATION + ".tmp"
	f, err := idx.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(f).Encode(idx); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return idx.root.Rename(tmp, INDEX_FILE_LOCATION)
}

func (idx *Index) Close() error {
	idx.isOpen = false
	err := idx.file.Close()
	if err != nil {
		return err
	}
	return idx.root.Close()
}

// Update the
func (idx *Index) Scan() ([]string, error) {
	var changed []string
	for path, entry := range idx.Tracked {
		differs, err := entry.differsFrom(path)
		if errors.Is(err, os.ErrNotExist) {
			idx.removeFile(path)
		} else if err != nil {
			return nil, err
		} else if differs {
			changed = append(changed, path)
		}
	}
	return changed, nil
}

func (idx *Index) Untracked() ([]string, error) {
	var files []string
	err := filepath.WalkDir(
		idx.RootPath,
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			file, err := filepath.Rel(idx.RootPath, path)
			if err != nil {
				return err
			}
			if _, ok := idx.Tracked[file]; !ok {
				files = append(files, file)
			}
			return nil
		},
	)
	return files, err
}

func (idx *Index) Add(path string) error {
	path, err := filepath.Rel(idx.RootPath, path)
	if err != nil {
		return err
	}
	info, err := idx.root.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("fatal: pathspec '%s' did not match any files", path)
	} else if err != nil {
		return err
	}
	// recursively add directories
	if info.IsDir() {
		subpath := filepath.Join(idx.RootPath, path)
		children, err := os.ReadDir(subpath)
		if err != nil {
			return err
		}
		for _, child := range children {
			err = idx.Add(filepath.Join(subpath, child.Name()))
			if err != nil {
				return err
			}
		}
		return nil
	}

	contents, err := idx.root.ReadFile(path)
	if err != nil {
		return err
	}

	idx.Tracked[path] = &Entry{
		IsOk:    false, // TODO: actually audit
		HashSum: sha1.Sum(contents),
		Lstat:   statFrom(info),
	}
	return nil
}
