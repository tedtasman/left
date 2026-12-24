package cli

import (
	"fmt"

	"github.com/tedtasman/left/internal/commands/apply"
	"github.com/tedtasman/left/internal/commands/audit"
	"github.com/tedtasman/left/internal/commands/initialize"
	"github.com/tedtasman/left/internal/commands/ls"
	"github.com/tedtasman/optionb/pkg/optionb"
)

// Handles an argument as a subcommand of 'left'.
func handleCommand(args []string, cwd string) {
	input := func() ([]string, string) { return optionb.NextArg(args), cwd }
	// sorted alphabetically
	switch args[0] {
	case "apply":
		apply.Run(input())
	case "audit":
		audit.Run(input())
	case "init":
		initialize.Run(input())
	case "ls":
		ls.Run(input())
	default:
		fmt.Printf("left: '%s' is not a left command. See 'left --help'.\n", args[0])
	}
}
