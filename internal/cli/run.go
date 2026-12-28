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
