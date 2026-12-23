// this is the header text

package audit

import (
	"crypto/sha1"
	"fmt"
	"path/filepath"

	"github.com/tedtasman/left/internal/left"
	"github.com/tedtasman/left/internal/target"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
)

const Description = "Check repository for compliance with the selected template\n"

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

	h := []byte("// this is the header text")
	header := &target.Header{
		Length:  len(h),
		HashSum: sha1.Sum(h),
	}

	err = execute(opts, cwd, header)

	if err != nil {
		fmt.Println(err)
	}
}

func execute(opts *optionb.Group, cwd string, header *target.Header) error {

	repo, err := left.OpenRepo(cwd)
	if err != nil {
		return err
	}

	defer repo.Close()

	idx, err := repo.LoadIndex(cwd, header)
	if err != nil {
		return err
	}
	defer idx.Close()

	err = idx.Scan(header)
	if err != nil {
		return err
	}

	invalid := idx.Invalid()

	fmt.Println("Invalid:")
	red := "\033[31m"
	reset := "\033[0m"
	for _, entry := range invalid {
		relPath, err := filepath.Rel(repo.RootPath, entry.Path)
		if err != nil {
			return err
		}
		fmt.Printf("%s   %s%s\n", red, relPath, reset)
	}
	return idx.Commit()
}
