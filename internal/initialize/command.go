package initialize

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tedtasman/left/pkg/cli"
)

type Command struct {
	opts cli.OptionSet
	args []string
}

func Entry() *cli.Entry {
	return &cli.Entry{
		Name:    "init",
		Factory: Factory,
		Usage:   Usage,
	}
}

func Usage() string {
	return "init [<directory>]"
}

func Factory(args []string) (cli.Command, error) {
	cmd := &Command{
		cli.OptionSet{},
		args[1:],
	}
	if err := cmd.Validate(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func (cmd *Command) Validate() error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("usage: left %s", Usage())
	}
	return nil
}

func (cmd *Command) Execute() (string, error) {
	var dirName string
	if len(cmd.args) != 0 && cmd.args[0] != "." {
		dirName = cmd.args[0]
	}
	err := cmd.setup(dirName)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%+v", cmd), nil
}

func (cmd *Command) setup(dirName string) error {
	return os.MkdirAll(filepath.Join(dirName, ".left"), 0o755)
}
