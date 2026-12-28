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

import "strings"

func Comment(leader string, text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = leader + " " + line
	}
	return strings.Join(out, "\n")
}

func UncommentLine(leader string, line string) string {
	return strings.TrimLeft(strings.TrimPrefix(line, leader), " ")
}

type SingleLineComment struct {
	Sequence string
}

type MultiLineComment struct {
	Leader  string
	Trailer string
}

func (s *SingleLineComment) Apply(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = s.Sequence + line
	}
	return strings.Join(out, "\n")
}

func (m *MultiLineComment) Apply(text string) string {
	return m.Leader + text + m.Trailer
}
