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
	"os"
	"path/filepath"
	"strings"
)

type Ignore struct {
	Bases map[string]bool
	Roots map[string]bool
	Dirs  map[string]bool
	repo  *Repo
}

func (ig *Ignore) Update() error {
	content, err := os.ReadFile(filepath.Join(ig.repo.RootPath, ".leftignore"))
	if err != nil {
		return err
	}
	patterns := strings.Split(string(content), "\n")
	for _, pattern := range patterns {
		ig.addPattern(pattern)
	}
	return err
}

func createIgnore(repo *Repo) (Ignore, error) {
	Ignore := Ignore{
		Roots: map[string]bool{".left/": true},
		Bases: map[string]bool{".leftignore": true},
		Dirs:  map[string]bool{},
		repo:  repo,
	}
	return Ignore, Ignore.Update()
}

func (ig *Ignore) has(path string) (bool, error) {
	matches, err := ig.matchesBase(path)
	if err != nil {
		return false, err
	} else if matches {
		return true, nil
	}

	matches, err = ig.matchesRoot(path)
	if err != nil {
		return false, err
	} else if matches {
		return true, nil
	}

	return ig.matchesDir(path), nil
}

func (ig *Ignore) matchesBase(path string) (bool, error) {
	base := filepath.Base(path)
	for glob := range ig.Bases {
		matches, err := filepath.Match(glob, base)
		if err != nil {
			return false, err
		}
		if matches {
			return true, nil
		}
	}
	return false, nil
}

func (ig *Ignore) matchesDir(path string) bool {
	if ig.Roots[filepath.Base(path)+"/"] {
		return true
	}
	last := ""
	for path != last {
		if ig.Dirs[filepath.Base(path)+"/"] {
			return true
		}
		last = path
		path = filepath.Dir(path)
	}
	return false
}

func (ig *Ignore) matchesRoot(path string) (bool, error) {
	for glob := range ig.Roots {
		if glob[len(glob)-1] == '/' {
			glob += "*"
		}
		matches, err := filepath.Match(glob, path)
		if err != nil {
			return false, err
		}
		if matches {
			return true, nil
		}
	}
	return false, nil
}

func (ig *Ignore) addPattern(pattern string) {
	if pattern == "" {
		return
	}
	if strings.Contains(pattern[:len(pattern)-1], "/") {
		ig.Roots[pattern] = true
	} else if pattern[len(pattern)-1] == '/' {
		ig.Dirs[pattern] = true
	} else {
		ig.Bases[pattern] = true
	}
}
