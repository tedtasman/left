package target

import "strings"

type Comment interface {
	Apply(text string) string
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
