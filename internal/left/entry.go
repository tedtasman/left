package left

import (
	"crypto/sha1"
	"io/fs"
	"os"
	"time"

	"github.com/tedtasman/left/internal/target"
)

type Entry struct {
	Path  string
	IsOk  bool
	Lstat Stat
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

// Checks if an entry has deviated from the header template.
// Compares lstat first. If lstat differs, checks hash for changed contents.
// Returns true if the file matches the template, or error for file loading issues
func (e *Entry) audit(header *target.HeaderSum) (bool, error) {
	info, err := os.Lstat(e.Path)
	if err != nil {
		// ENOENT for deleted file propagates
		return false, err
	}

	lstat := statFrom(info)
	if lstat == e.Lstat {
		// no changes to metadata, assume identical
		return e.IsOk, nil
	}

	contents, err := os.ReadFile(e.Path)
	if err != nil {
		return false, err
	}
	if (len(contents) < header.Length) || sha1.Sum(contents[:header.Length]) != header.HashSum {
		// if too short or hash doesn't match, mark as such
		e.IsOk = false
	} else {
		// if sufficient length and header matches, is ok
		e.IsOk = true
	}

	e.Lstat = lstat
	return e.IsOk, nil
}
