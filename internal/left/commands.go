package left

import (
	"fmt"
	"os"

	"github.com/tedtasman/left/internal/add"
	"github.com/tedtasman/left/internal/initialize"
	"github.com/tedtasman/optionb/pkg/optionb"
)

// Handles an argument as a subcommand of 'left'.
func handleCommand(args []string, cwd string) {
	switch args[0] {
	// sorted alphabetically
	case "add":
		add.Run(optionb.NextArg(args), cwd)
	case "init":
		initialize.Run(optionb.NextArg(args), cwd)
	default:
		fmt.Printf("left: '%s' is not a left command. See 'left --help'.\n", os.Args[1])
	}
}
