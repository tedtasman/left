package apply

import (
	"fmt"

	"github.com/tedtasman/left/internal/left"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
)

const Description = "Apply the selected template to invalid files in the repository\n"

const usage = "" +
	Description +
	"\n" +
	"Usage: apply [<options>] [--] [<pathspec>...]\n" +
	"\n" +
	"Options:\n" +
	// in alphabetical order on long flag
	"   -h, --help \t\t show this message\n" +
	""

func Run(args []string, cwd string) {
	opts := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'h', Long: "help", Value: help},
		},
	}

	// TODO: should treat rest as pathspecs
	_, err := opts.ParseArguments(args)
	if err != nil {
		fmt.Println(err)
		return
	} else if opts.Has(help) {
		fmt.Printf(usage)
		return
	}

	err = execute(opts, cwd)
	if err != nil {
		fmt.Println(err)
	}
}

func execute(opts *optionb.Group, cwd string) error {
	instance, err := left.LoadInstance(cwd)
	if err != nil {
		return err
	}

	err = instance.Index.Scan()
	if err != nil {
		return err
	}

	invalid := instance.Index.Invalid()
	for _, entry := range invalid {
		err = entry.Apply(instance.Config.Header, instance.Config.CommentStyles)
		if err != nil {
			return err
		}
	}

	return nil
}
