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

// func (ic *Ignore) Update() ([]string, error) {
// 	var removed []string
// 	new := map[string]bool{}
// 	didChange, err := ic.changed()
// 	if err != nil && !errors.Is(err, os.ErrNotExist) {
// 		return removed, err
// 	}
// 	if !didChange {
// 		return removed, nil
// 	}
// 	globs, err := ic.matches()
// 	if err != nil {
// 		return removed, err
// 	}
// 	fmt.Printf("Globs: %v\n", globs)
// 	for _, glob := range globs {
// 		if glob == "" {
// 			continue
// 		}

// 		fmt.Printf("Joined: %s\n", filepath.Join(ic.repo.basePath, glob))

// 		matches, err := filepath.Glob(filepath.Join(ic.repo.basePath, glob))
// 		fmt.Printf("Matches: %v\n", matches)

// 		if err != nil {
// 			return removed, err
// 		}
// 		for _, match := range matches {
// 			relPath, err := filepath.Rel(ic.repo.basePath, match)
// 			if err != nil {
// 				return removed, err
// 			}
// 			new[relPath] = true
// 		}
// 	}

// 	for path := range ic.Set {
// 		if !new[path] {
// 			removed = append(removed, path)
// 		}
// 	}

// 	ic.Set = new
// 	fmt.Printf("Ignore: %v\n", ic.Set)
// 	fmt.Printf("Removed: %v\n", removed)
// 	return removed, nil
// }
