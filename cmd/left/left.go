package main

import (
	"fmt"
	"os"

	"github.com/tedtasman/left/internal/add"
	"github.com/tedtasman/left/internal/initialize"
	"github.com/tedtasman/left/pkg/cli"
)

func main() {

	c := cli.New()
	c.AddCommand(initialize.Entry())
	c.AddCommand(add.Entry())

	cmd, err := cli.NewCommand(os.Args, c)
	if err != nil {
		fmt.Println(err)
		return
	}
	output, err := cmd.Execute()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(output)
}
