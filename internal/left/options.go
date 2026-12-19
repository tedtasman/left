package left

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
