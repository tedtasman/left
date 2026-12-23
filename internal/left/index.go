package left

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tedtasman/left/internal/target"
)

const INDEX_FILE_LOCATION = ".left/index"

type Index struct {
	Entries        map[string]*Entry
	ignore         Ignore
	header         *target.Header
	invalidEntries []*Entry
	repo           *Repo
	file           *os.File
	isOpen         bool
}

// Creates a new index at .left/index and commits it to disk
// if there is already an existing index, returns nil, nil
// otherwise returns the created index
func (r *Repo) CreateIndex(header *target.Header) (*Index, error) {
	// check if index already exists
	_, err := r.root.Lstat(INDEX_FILE_LOCATION)
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return nil, err
		}
		return nil, nil
	}

	// create the file
	f, err := r.root.OpenFile(INDEX_FILE_LOCATION, os.O_CREATE|os.O_RDONLY, 0o644)
	if err != nil {
		return nil, err
	}

	ignore, err := createIgnore(r)
	if err != nil {
		return nil, err
	}

	idx := &Index{
		Entries:        map[string]*Entry{},
		ignore:         ignore,
		header:         header,
		invalidEntries: []*Entry{},
		repo:           r,
		file:           f,
		isOpen:         true,
	}

	return idx, idx.Commit()
}

// Loads the index for the left repository
func (r *Repo) LoadIndex(cwd string, header *target.Header) (*Index, error) {
	f, err := r.root.Open(INDEX_FILE_LOCATION)
	if err != nil {
		return nil, err
	}

	ignore, err := createIgnore(r)
	if err != nil {
		return nil, err
	}

	idx := &Index{
		ignore:         ignore,
		header:         header,
		invalidEntries: []*Entry{},
		repo:           r,
		file:           f,
		isOpen:         true,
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

	return idx, nil
}

// Writes the in-memory index back to disk
func (idx *Index) Commit() error {
	if !idx.isOpen {
		return fmt.Errorf("cannot commit to already closed index")
	}
	tmp := INDEX_FILE_LOCATION + ".tmp"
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
	return idx.repo.root.Rename(tmp, INDEX_FILE_LOCATION)
}

func (idx *Index) Close() error {
	idx.isOpen = false
	return idx.file.Close()
}

func (idx *Index) Prune(evictList []string) error {
	for _, path := range evictList {
		delete(idx.Entries, path)
	}
	return nil
}

// Scans the directory for untracked valid files, adds them to the index, and audits them
func (idx *Index) Scan(header *target.Header) error {
	return filepath.WalkDir(
		idx.repo.RootPath,
		idx.handleEntry,
	)
}

func (idx *Index) Invalid() []*Entry {
	slices.SortFunc(idx.invalidEntries, func(a *Entry, b *Entry) int { return strings.Compare(a.Path, b.Path) })
	return idx.invalidEntries
}

func (idx *Index) handleEntry(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	relPath, err := filepath.Rel(idx.repo.RootPath, path)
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

	entry, tracked := idx.Entries[path]
	if ignore {
		if tracked {
			delete(idx.Entries, path)
		}
		return nil
	}

	if !tracked {
		entry, err = idx.checkNew(path)
		if err != nil {
			return err
		}
	}

	if entry == nil {
		return nil
	}

	isValid, err := entry.audit(idx.header)
	if err != nil {
		return err
	}
	if !isValid {
		idx.invalidEntries = append(idx.invalidEntries, entry)
	}

	return nil
}

// Check if a file needs to be added and audit it. Returns false if it's invalid
func (idx *Index) checkNew(path string) (*Entry, error) {
	if _, ok := idx.Entries[path]; ok {
		return nil, nil
	}
	newEntry := &Entry{
		Path: path,
	}
	idx.Entries[path] = newEntry

	return newEntry, nil
}
