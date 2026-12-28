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

package target

import (
	"crypto/sha1"
	"strings"
)

type HeaderSum struct {
	LineCount int
	Length    int
	HashSum   [20]byte
}

type Header struct {
	Text string
}

func (h *Header) Sum() *HeaderSum {
	lineCount := strings.Count(h.Text, "\n") + 1
	asBytes := []byte(h.Text)
	return &HeaderSum{
		LineCount: lineCount,
		Length:    len(asBytes),
		HashSum:   sha1.Sum(asBytes),
	}
}
