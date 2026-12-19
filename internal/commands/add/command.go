package add

import (
	"fmt"

	"github.com/tedtasman/left/internal/repository"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
	all
)

const Description = "Add file contents to the index\n"

const usage = "" +
	Description +
	"\n" +
	"Usage: add [<options>] [--] <pathspec>...\n" +
	"\n" +
	"Options:\n" +
	// in alphabetical order on long flag
	"   -A, --all \t add all files in the current working tree\n" +
	"   -h, --help \t show this message\n" +
	""

func Run(args []string, cwd string) {
	opts := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'h', Long: "help", Value: help},
			{Short: 'A', Long: "all", Value: all},
		},
	}
	paths, err := opts.ParseArguments(args)
	if err != nil {
		fmt.Println(err)
		return
	} else if opts.Has(help) {
		fmt.Printf(usage)
		return
	}

	idx, err := repository.LoadIndex(cwd)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%v\n", idx)
	if len(paths) == 0 {
		fmt.Println("Nothing specified, nothing added.")
		return
	}
	for _, path := range paths {
		fmt.Printf("Added %s", path)
	}
}
