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
