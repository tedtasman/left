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
