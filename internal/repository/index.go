package repository

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const INDEX_FILE_LOCATION = ".left/index"

type Index struct {
	tracked      map[string]*Entry
	noncompliant map[string]*Entry
	RootPath     string
}

// opens the index file located at INDEX_FILE_LOCATION from rootPath
func openIndex(cwd string, flag int) (*os.File, error) {
	rootPath, err := findRoot(cwd)
	if err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(rootPath, INDEX_FILE_LOCATION), flag, 0)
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

// deletes a file from the tracked and noncompliant indexes
func (idx *Index) removeFile(path string) {
	delete(idx.noncompliant, path)
	delete(idx.tracked, path)
}

func (idx *Index) write(f *os.File) error {
	err := gob.NewEncoder(f).Encode(idx)
	if err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func CreateIndex(rootPath string) (*Index, error) {
	idx := &Index{RootPath: rootPath}
	f, err := os.Create(filepath.Join(rootPath, INDEX_FILE_LOCATION))
	if err != nil {
		return nil, err
	}
	err = idx.write(f)
	if err != nil {
		return nil, err
	}
	return idx, nil
}

// Writes the in-memory index back to disk
func (idx *Index) Commit() error {
	f, err := openIndex(idx.RootPath, os.O_WRONLY)
	if err != nil {
		return err
	}
	return idx.write(f)
}

// Loads the index for the left repository
func LoadIndex(cwd string) (*Index, error) {
	f, err := openIndex(cwd, os.O_RDONLY)
	if err != nil {
		return nil, err
	}
	idx := &Index{}
	err = gob.NewDecoder(f).Decode(idx)
	if err != nil {
		f.Close()
		return nil, err
	}
	return idx, f.Close()
}

// Update the
func (idx *Index) Scan() ([]string, error) {
	var changed []string
	for path, entry := range idx.tracked {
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
			file := filepath.Join(path, d.Name())
			if _, ok := idx.tracked[file]; !ok {
				files = append(files, file)
			}
			return nil
		},
	)
	return files, err
}
