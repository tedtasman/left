package cli

import (
	"fmt"
	"path/filepath"
)

type Command interface {
	Execute() (string, error)
	Validate() error
}

func NewCommand(args []string, cmds Cli) (Command, error) {

	base := filepath.Base(args[0])

	if len(args) < 2 {
		return nil, fmt.Errorf("%s", usage(base, cmds))
	}

	if args[1] == "--help" {
		return nil, fmt.Errorf("%s", usage(base, cmds))
	}

	entry, exists := cmds[args[1]]
	if !exists {
		return nil, fmt.Errorf("%s: '%s' is not a %s command. See '%s --help'.", base, args[1], base, base)
	}

	cmd, err := entry.Factory(args[1:])
	if err != nil {
		return nil, err
	}

	return cmd, nil
}
