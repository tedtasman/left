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
	"bufio"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tedtasman/left/internal/target"
)

const SHEBANG = "!"

type Entry struct {
	AbsPath       string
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

func (e *Entry) commentPrefixChanged(commentStyles map[string]string) (bool, error) {
	newPrefix, ok := commentStyles[filepath.Ext(e.AbsPath)]
	if !ok {
		return false, fmt.Errorf("comment style not defined for '%s' (extension '%s')", e.AbsPath, filepath.Ext(e.AbsPath))
	}

	if e.CommentPrefix != newPrefix {
		e.CommentPrefix = newPrefix
		return true, nil
	}
	return false, nil
}

// Checks if an entry has deviated from the header template.
// Compares lstat first. If lstat differs, checks hash for changed contents.
// Returns true if the file matches the template, or error for file loading issues
func (e *Entry) audit(header *target.HeaderSum, commentStyles map[string]string, force bool) (bool, error) {
	info, err := os.Lstat(e.AbsPath)
	if err != nil {
		// ENOENT for deleted file propagates
		return false, fmt.Errorf("Entry.audit : %v", err)
	}
	lstat := statFrom(info)

	changed, err := e.commentPrefixChanged(commentStyles)
	if err != nil {
		return false, err
	}

	if lstat == e.Lstat && !force && !changed {
		// no changes to metadata, unchanged prefix, not forced, assume identical
		return e.IsOk, nil
	}

	file, err := os.Open(e.AbsPath)
	if err != nil {
		return false, err
	}
	defer file.Close()

	fileHead := make([]byte, header.Length)
	scanner := bufio.NewScanner(file)
	i := 0
	cursor := 0

	// skip shebangs
	for scanner.Scan() && strings.HasPrefix(target.UncommentLine(e.CommentPrefix, scanner.Text()), SHEBANG) {
	}

	for i < header.LineCount {
		lineBytes := []byte(target.UncommentLine(e.CommentPrefix, scanner.Text()))
		for j, b := range lineBytes {
			if cursor+j >= header.Length {
				e.IsOk = false
				return false, nil
			}
			fileHead[cursor+j] = b
		}

		more := scanner.Scan()
		if !more {
			return false, nil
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

func (e *Entry) Apply(header *target.Header, commentStyles map[string]string) error {
	if e.IsOk {
		return nil
	}

	info, err := os.Lstat(e.AbsPath)
	if err != nil {
		return err
	}

	currentFile, err := os.Open(e.AbsPath)
	if err != nil {
		return err
	}
	defer currentFile.Close()

	tmp := e.AbsPath + ".tmp"
	swapFile, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode())

	if err != nil {
		return err
	}
	defer swapFile.Close()

	_, err = e.commentPrefixChanged(commentStyles)
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(currentFile)
	// skip shebangs
	more := scanner.Scan()
	for more && strings.HasPrefix(target.UncommentLine(e.CommentPrefix, scanner.Text()), SHEBANG) {
		_, err = swapFile.WriteString(scanner.Text())
		if err != nil {
			return err
		}
		_, err = swapFile.WriteString("\n")
		if err != nil {
			return err
		}
		more = scanner.Scan()
	}

	_, err = swapFile.WriteString(target.Comment(e.CommentPrefix, header.Text) + "\n")
	if err != nil {
		return err
	}

	_, err = swapFile.WriteString("\n")

	for more {
		_, err = swapFile.WriteString(scanner.Text())
		if err != nil {
			return err
		}
		_, err = swapFile.WriteString("\n")
		if err != nil {
			return err
		}
		more = scanner.Scan()
	}

	err = scanner.Err()
	if err != nil {
		return err
	}

	err = swapFile.Sync()
	if err != nil {
		return err
	}

	err = os.Rename(tmp, e.AbsPath)
	if err != nil {
		return err
	}

	e.IsOk = true
	return nil
}
