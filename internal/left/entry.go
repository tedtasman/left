package left

import (
	"bufio"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/tedtasman/left/internal/target"
)

type Entry struct {
	Path          string
	IsOk          bool
	Lstat         Stat
	CommentPrefix string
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
func (e *Entry) audit(header *target.HeaderSum, commentStyles map[string]string, force bool) (bool, error) {
	info, err := os.Lstat(e.Path)
	if err != nil {
		// ENOENT for deleted file propagates
		return false, err
	}
	lstat := statFrom(info)

	newPrefix, ok := commentStyles[filepath.Ext(e.Path)]
	if !ok {
		return false, fmt.Errorf("comment style not defined for '%s' (extension '%s')", e.Path, filepath.Ext(e.Path))
	}

	if e.CommentPrefix != newPrefix {
		// if prefix has changed, must re-audit
		e.CommentPrefix = newPrefix
	} else if lstat == e.Lstat && !force {
		// no changes to metadata, unchanged prefix, not forced, assume identical
		return e.IsOk, nil
	}

	file, err := os.Open(e.Path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	fileHead := make([]byte, header.Length)
	scanner := bufio.NewScanner(file)
	i := 0
	cursor := 0
	for i < header.LineCount && scanner.Scan() {
		lineBytes := []byte(target.UncommentLine(e.CommentPrefix, scanner.Text()))
		for j, b := range lineBytes {
			if cursor+j >= header.Length {
				e.IsOk = false
				return false, nil
			}
			fileHead[cursor+j] = b
		}
		i++
	}

	if scanner.Err() != nil {
		return false, scanner.Err()
	}

	if sha1.Sum(fileHead) != header.HashSum {
		e.IsOk = false
	} else {
		e.IsOk = true
	}

	e.Lstat = lstat
	return e.IsOk, nil
}
