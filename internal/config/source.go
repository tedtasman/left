package config

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type SourceKind int

const (
	UrlSource SourceKind = iota
	FileSource
)

type Source struct {
	Kind SourceKind
	Pth  string
}

func (s *Source) Load() ([]byte, error) {
	switch s.Kind {
	case UrlSource:
		return s.loadUrl()
	case FileSource:
		return s.loadFile()
	}
	return nil, fmt.Errorf("Invalid source kind: %d", s.Kind)
}

func (s *Source) loadUrl() ([]byte, error) {
	req, err := http.NewRequest("GET", s.Pth, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "licensor/0.0 (+https://github.com/tedtasman/licensor)")
	req.Header.Set("Accept", "*/*")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 199 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("Failed to fetch %s: %s", s.Pth, resp.Status)
	}

	contents, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return contents, nil
}

func (s *Source) loadFile() ([]byte, error) {
	contents, err := os.ReadFile(s.Pth)
	if err != nil {
		return nil, err
	}
	return contents, nil
}
