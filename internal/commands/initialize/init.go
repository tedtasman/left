// This is a sample header
package initialize

import (
	"fmt"
	"path/filepath"

	"github.com/tedtasman/left/internal/left"
	"github.com/tedtasman/left/internal/target"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
	license
)

const Description = "Create an empty left repository or initialize an existing one\n"

const usage = "" +
	Description +
	"\n" +
	"Usage: init [<options>] [--] <pathspec>...\n" +
	"\n" +
	"Options:\n" +
	// in alphabetical order on long flag
	"   -h, --help \t\t show this message\n" +
	"   -l, --license <TYPE>\t specify the license type to use in the initialized repository\n" +
	""

func Run(args []string, cwd string) {
	opts := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'h', Long: "help", Value: help},
			{Short: 'l', Long: "license", Value: license},
		},
	}

	rest, err := opts.ParseArguments(args)
	if err != nil {
		fmt.Println(err)
		return
	} else if opts.Has(help) || len(rest) > 1 {
		fmt.Println(opts.Has(help))
		fmt.Printf(usage)
		return
	}

	header := &target.Header{
		Text: "this is the header text",
	}

	if len(rest) == 0 {
		err = execute(opts, cwd, ".", header)
	} else {
		err = execute(opts, cwd, rest[0], header)
	}
	if err != nil {
		fmt.Println(err)
	}
}

func execute(opts *optionb.Group, cwd string, path string, header *target.Header) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}

	instance, err := left.CreateInstance(path, header)
	if err != nil {
		return err
	}

	err = instance.Index.Scan()
	if err != nil {
		return err
	}

	fmt.Printf("Initialized a new left repository at %s\n", path)
	return nil
}
