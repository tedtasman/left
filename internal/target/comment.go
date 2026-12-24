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
