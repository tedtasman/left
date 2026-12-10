package main

import (
	"fmt"
	"os"
	"path/filepath"

	mapset "github.com/deckarep/golang-set/v3"
	"github.com/tedtasman/licensor/internal/body"
	"github.com/tedtasman/licensor/internal/command"
	"github.com/tedtasman/licensor/internal/config"
)

func main() {
	directory, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	flags := mapset.NewSet[command.Flag]()
	if len(os.Args) > 1 {
		for _, flag := range os.Args[1:] {
			flags.Add(command.Flag(flag[1:]))
		}
	}

	cmd := &command.Command{
		Directory:   directory,
		LicenseName: "test",
		Flags:       flags,
		Globs:       nil,
	}

	lCfg := &config.License{
		Directory: directory,
		Body: config.Source{
			Kind: config.UrlSource,
			Pth:  "https://www.gnu.org/licenses/gpl-3.0.md",
		},
		Header: config.Source{
			Kind: config.FileSource,
			Pth:  filepath.Join(directory, "test/licenses/toy/header.txt"),
		},
	}

	err = body.Create(cmd, lCfg)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.Exit(0)
}
