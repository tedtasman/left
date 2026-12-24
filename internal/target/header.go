package target

import "crypto/sha1"

type HeaderSum struct {
	Length  int
	HashSum [20]byte
}

type Header struct {
	Text string
}

func (h *Header) Sum() *HeaderSum {
	asBytes := []byte(h.Text)
	return &HeaderSum{
		Length:  len(asBytes),
		HashSum: sha1.Sum(asBytes),
	}
}
