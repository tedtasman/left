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
