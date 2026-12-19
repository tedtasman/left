package left

import (
	"fmt"

	"github.com/tedtasman/optionb/pkg/optionb"
)

// Parses arguments and runs the matching command. Strips the first argument.
func Run(args []string, cwd string) {
	// strip off first argument
	args = optionb.NextArg(args)
	if len(args) == 0 {
		fmt.Printf(fullUsage)
		return
	} else if args[0][0] == '-' {
		handleOption(args, cwd)
	} else {
		handleCommand(args, cwd)
	}
}
