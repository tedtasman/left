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
	"fmt"

	"github.com/tedtasman/left/internal/target"
)

type Instance struct {
	Config *Config
	Index  *Index
	Repo   *Repo
}

func CreateInstance(rootPath string, header *target.Header) (*Instance, error) {
	repo, err := CreateRepo(rootPath)
	if err != nil {
		return nil, err
	}

	config, err := CreateLocalConfig(repo, header)
	if err != nil {
		return nil, err
	}

	fmt.Println(config)

	index, err := CreateIndex(repo, header.Sum(), config.CommentStyles)
	if err != nil {
		return nil, err
	}

	return &Instance{config, index, repo}, nil
}

func LoadInstance(cwd string) (*Instance, error) {
	repo, err := LoadRepo(cwd)
	if err != nil {
		return nil, err
	}

	config, err := LoadConfig(repo)
	if err != nil {
		return nil, err
	}

	index, err := LoadIndex(repo, config.CommentStyles)
	if err != nil {
		return nil, err
	}

	return &Instance{config, index, repo}, nil
}
