package add

import (
	"fmt"

	"github.com/tedtasman/left/pkg/cli"
)

type Command struct {
	opts cli.OptionSet
	args []string
}

func Entry() *cli.Entry {
	return &cli.Entry{
		Name:    "add",
		Factory: Factory,
		Usage:   Usage,
	}
}

func Usage() string {
	return "add [<options>] [--] <pathspec>..."
}

func Factory(args []string) (cli.Command, error) {
	return nil, fmt.Errorf("left: add is not implemented")
}

func (cmd *Command) Validate() error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("usage: left %s", Usage())
	}
	return nil
}

func (cmd *Command) Execute() (string, error) {
	return fmt.Sprintf("%+v", *cmd), nil
}
