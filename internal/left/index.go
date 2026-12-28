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
	"encoding/gob"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tedtasman/left/internal/target"
)

const INDEX_NAME = "index"

type Index struct {
	Entries        map[string]*Entry
	HeaderSum      *target.HeaderSum
	commentStyles  map[string]string
	ignore         Ignore
	invalidEntries []*Entry
	repo           *Repo
}

// Creates a new index at .left/index and commits it to disk
// if there is already an existing index, returns nil, nil
// otherwise returns the created index
func CreateIndex(r *Repo, headerSum *target.HeaderSum, commentStyles map[string]string) (*Index, error) {
	// create the file
	f, err := r.root.Create(filepath.Join(LOCAL_LEFT_DIR, INDEX_NAME))
	if err != nil {
		return nil, fmt.Errorf("CreateIndex: %v", err)
	}
	err = f.Close()
	if err != nil {
		return nil, fmt.Errorf("CreateIndex: %v", err)
	}

	ignore, err := createIgnore(r)
	if err != nil {
		return nil, err
	}

	idx := &Index{
		Entries:        map[string]*Entry{},
		HeaderSum:      headerSum,
		commentStyles:  commentStyles,
		ignore:         ignore,
		invalidEntries: []*Entry{},
		repo:           r,
	}

	return idx, idx.Commit()
}

// Loads the index for the left repository
func LoadIndex(r *Repo, commentStyles map[string]string) (*Index, error) {
	f, err := r.root.Open(filepath.Join(LOCAL_LEFT_DIR, INDEX_NAME))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	ignore, err := createIgnore(r)
	if err != nil {
		return nil, err
	}

	idx := &Index{
		commentStyles:  commentStyles,
		ignore:         ignore,
		invalidEntries: []*Entry{},
		repo:           r,
	}
	err = gob.NewDecoder(f).Decode(idx)
	if err != nil {
		return nil, err
	}

	idx.ignore.repo = r

	err = idx.ignore.Update()
	if err != nil {
		return nil, err
	}

	return idx, idx.Commit()
}

// Writes the in-memory index back to disk
func (idx *Index) Commit() error {
	tmp := filepath.Join(LOCAL_LEFT_DIR, INDEX_NAME) + ".tmp"
	f, err := idx.repo.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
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
	return idx.repo.root.Rename(tmp, filepath.Join(LOCAL_LEFT_DIR, INDEX_NAME))
}

func (idx *Index) Prune(evictList []string) error {
	for _, path := range evictList {
		delete(idx.Entries, path)
	}
	return nil
}

// Scans the directory for untracked valid files, adds them to the index, and audits them
func (idx *Index) Scan() error {
	err := filepath.WalkDir(
		idx.repo.RootPath,
		idx.handleEntry,
	)
	if err != nil {
		return err
	}
	return idx.Commit()
}

func (idx *Index) Invalid() []*Entry {
	slices.SortFunc(idx.invalidEntries, func(a *Entry, b *Entry) int { return strings.Compare(a.AbsPath, b.AbsPath) })
	return idx.invalidEntries
}

func (idx *Index) handleEntry(absPath string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	relPath, err := filepath.Rel(idx.repo.RootPath, absPath)
	if err != nil {
		return err
	}
	if d.IsDir() {
		if idx.ignore.matchesDir(relPath) {
			return fs.SkipDir
		}
		return nil
	}

	ignore, err := idx.ignore.has(relPath)
	if err != nil {
		return err
	}

	entry, tracked := idx.Entries[absPath]
	if ignore {
		if tracked {
			delete(idx.Entries, absPath)
		}
		return nil
	}

	if !tracked {
		entry, err = idx.checkNew(absPath)
		if err != nil {
			return err
		}
	}

	if entry == nil {
		return nil
	}

	isValid, err := entry.audit(idx.HeaderSum, idx.commentStyles, false)
	if err != nil {
		return err
	}
	if !isValid {
		idx.invalidEntries = append(idx.invalidEntries, entry)
	}

	return nil
}

// Check if a file needs to be added and audit it. Returns false if it's invalid
func (idx *Index) checkNew(absPath string) (*Entry, error) {
	if _, ok := idx.Entries[absPath]; ok {
		return nil, nil
	}
	newEntry := &Entry{
		AbsPath: absPath,
	}
	idx.Entries[absPath] = newEntry

	return newEntry, nil
}
