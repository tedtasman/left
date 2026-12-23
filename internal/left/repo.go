package left

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Repo struct {
	RootPath string
	root     *os.Root
	isOpen   bool
}

func OpenRepo(cwd string) (*Repo, error) {
	last := "/"
	for cwd != last {
		info, err := os.Stat(filepath.Join(cwd, ".left"))
		// Keep searching on not exist error
		if !errors.Is(err, os.ErrNotExist) {
			if err != nil { // propagate other errors
				return nil, err
			} else if info.IsDir() { // ignore files named .left
				return createRepo(cwd)
			}
		}
		last = cwd
		cwd = filepath.Dir(cwd)
	}
	return nil, fmt.Errorf("fatal: not a left repository (or any of the parent directories)")
}

func createRepo(rootPath string) (*Repo, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, err
	}
	return &Repo{rootPath, root, true}, nil
}

func (r *Repo) Close() error {
	r.isOpen = false
	return r.root.Close()
}

// Adds a file to the index. Filepath must be relative to the repository root
// func (idx *Index) Add(relPath string) error {
// 	info, err := idx.root.Lstat(relPath)
// 	if errors.Is(err, os.ErrNotExist) {
// 		return fmt.Errorf("fatal: pathspec '%s' did not match any files", relPath)
// 	} else if err != nil {
// 		return err
// 	}
// 	// recursively add directories
// 	if info.IsDir() {
// 		children, err := os.ReadDir(filepath.Join(idx.RootPath, relPath))
// 		if err != nil {
// 			return err
// 		}
// 		for _, child := range children {
// 			err = idx.Add(filepath.Join(relPath, child.Name()))
// 			if err != nil {
// 				return err
// 			}
// 		}
// 		return nil
// 	}

// 	contents, err := idx.root.ReadFile(relPath)
// 	if err != nil {
// 		return err
// 	}

// 	idx.TrackedFiles[relPath] = &Entry{
// 		IsOk:    false, // TODO: actually audit
// 		Lstat:   statFrom(info),
// 	}
// 	return nil
// }
