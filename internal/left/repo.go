// This file is part of Left.
// 
// Left is free software: you can redistribute it and/or modify it under the terms of the GNU
// General Public License as published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
// 
// Left is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without
// even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU
// General Public License for more details.
// 
// You should have received a copy of the GNU General Public License along with Left. If not,
// see <https://www.gnu.org/licenses/>. 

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

func CreateRepo(rootPath string) (*Repo, error) {
	repo, err := newRepo(rootPath)
	if err != nil {
		return nil, err
	}

	// create the .left/ dir
	err = repo.root.Mkdir(LOCAL_LEFT_DIR, 0o755)
	if err != nil {
		return nil, fmt.Errorf("CreateRepo: %v", err)
	}

	return repo, nil
}

func LoadRepo(cwd string) (*Repo, error) {
	last := "/"
	for cwd != last {
		info, err := os.Stat(filepath.Join(cwd, ".left"))
		// Keep searching on not exist error
		if !errors.Is(err, os.ErrNotExist) {
			if err != nil { // propagate other errors
				return nil, err
			} else if info.IsDir() { // ignore files named .left
				return newRepo(cwd)
			}
		}
		last = cwd
		cwd = filepath.Dir(cwd)
	}
	return nil, fmt.Errorf("fatal: not a left repository (or any of the parent directories)")
}

func newRepo(rootPath string) (*Repo, error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return nil, err
	}
	return &Repo{
		RootPath: rootPath,
		root:     root,
		isOpen:   true,
	}, nil
}

func (r *Repo) Close() error {
	r.isOpen = false
	return r.root.Close()
}
