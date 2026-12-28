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
	req.Header.Set("User-Agent", "left/1.0 (+https://github.com/tedtasman/left)")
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
