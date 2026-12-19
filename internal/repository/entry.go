package repository

import (
	"crypto/sha1"
	"io/fs"
	"os"
	"time"
)

type Entry struct {
	IsOk    bool
	HashSum [20]byte
	Lstat   Stat
}

type Stat struct {
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
	IsDir   bool
}

// Serializable projection of fileinfo. Missing sys and filename
func statFrom(info os.FileInfo) Stat {
	return Stat{
		info.Size(),
		info.Mode(),
		info.ModTime(),
		info.IsDir(),
	}
}

// Checks if a filepath differs from the entry.
// Compares lstat first. If lstat differs, checks hash for changed contents.
// If contents are identical, Entry.lstat is updated.
// Returns true if the file has changed, or error for file loading issues
func (e *Entry) differsFrom(path string) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		// ENOENT for deleted file propagates
		return true, err
	}
	lstat := statFrom(info)
	// no changes to metadata, assume identical
	if lstat == e.Lstat {
		return false, nil
	}
	// only load if metadata changed
	contents, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	// hash and compare
	if sha1.Sum(contents) == e.HashSum {
		// update metadata if contents unchanged
		e.Lstat = lstat
		return false, nil
	}
	return true, nil
}
