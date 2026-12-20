package audit

import (
	"fmt"

	"github.com/tedtasman/left/internal/repository"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
)

const Description = "Create an empty left repository or initialize an existing one\n"

const usage = "" +
	Description +
	"\n" +
	"Usage: audit [<options>] [--] [<pathspec>...]\n" +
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
	idx, err := repository.LoadIndex(cwd)
	if err != nil {
		return err
	}
	defer idx.Close()
	changed, err := idx.Scan()
	if err != nil {
		return err
	}
	untracked, err := idx.Untracked()
	if err != nil {
		return err
	}
	fmt.Println("Changed:")
	for _, file := range changed {
		fmt.Printf("   %s\n", file)
	}
	fmt.Printf("\nUntracked: %d", len(untracked))
	return idx.Commit()
}
