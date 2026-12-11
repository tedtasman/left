package main

import (
	"fmt"
	"os"

	"github.com/tedtasman/left/internal/command"
)

func main() {
	// directory, err := os.Getwd()
	// if err != nil {
	// 	fmt.Println(err)
	// 	os.Exit(1)
	// }

	_, err := command.New(os.Args[1:])
	if err != nil {
		fmt.Printf("left: %s", err)
	}

	// lCfg := &config.License{
	// 	Directory: directory,
	// 	Body: config.Source{
	// 		Kind: config.UrlSource,
	// 		Pth:  "https://www.gnu.org/licenses/gpl-3.0.md",
	// 	},
	// 	Header: config.Source{
	// 		Kind: config.FileSource,
	// 		Pth:  filepath.Join(directory, "test/licenses/toy/header.txt"),
	// 	},
	// }

	// err = body.Create(cmd, lCfg)
	// if err != nil {
	// 	fmt.Println(err)
	// 	os.Exit(1)
	// }
	// os.Exit(0)
}
