package add

import (
	"fmt"
	"path/filepath"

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
	defer idx.Close()

	if len(paths) == 0 {
		fmt.Println("Nothing specified, nothing added.")
		return
	}
	for _, path := range paths {
		// evaluate paths relative to cwd
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		// get all paths relative to repo root
		relPath, err := filepath.Rel(idx.RootPath, path)
		if err != nil {
			fmt.Println(err)
		}
		err = idx.Add(relPath)
		if err != nil {
			fmt.Println(err)
			return
		}
	}
	err = idx.Commit()
	if err != nil {
		fmt.Println(err)
	}
}
