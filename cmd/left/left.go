package main

import (
	"fmt"
	"os"

	"github.com/tedtasman/left/internal/left"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	left.Run(os.Args, cwd)
}
