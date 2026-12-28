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
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tedtasman/optionb/pkg/optionb"
)

// Handles an argument as an option on 'left'.
func handleOption(args []string, cwd string) {
	switch args[0] {
	case "-h", "--help":
		fmt.Printf(fullUsage)
	case "-v", "--version":
		fmt.Println("left version 0.1.0")
	case "-C":
		changeDirectory(optionb.NextArg(args), cwd)
	default:
		fmt.Printf("unknown option: %s\n", args[0])
	}
}

// Handles the -C flag. Calls run after changing directory.
func changeDirectory(args []string, cwd string) {
	if len(args) == 0 {
		fmt.Println("no directory given for '-C' option")
		fmt.Printf(usage)
		return
	}
	targetDir := args[0]
	if !filepath.IsAbs(args[0]) {
		targetDir = filepath.Join(cwd, targetDir)
	}

	if _, err := os.Stat(targetDir); errors.Is(err, os.ErrNotExist) {
		fmt.Printf("fatal: cannot change to '%s': No such file or directory\n", args[0])
		os.Exit(1)
	}
	fmt.Printf("changing directory to %s\n", targetDir)
	Run(args, targetDir)
}
