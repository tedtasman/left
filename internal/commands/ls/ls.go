package ls

import (
	"fmt"

	"github.com/tedtasman/left/internal/repository"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
	audit
	sum
)

const Description = "Show information about the files in the index\n"

const usage = "" +
	Description +
	"\n" +
	"Usage: ls-files [<options>]\n" +
	"\n" +
	"Options:\n" +
	// in alphabetical order on long flag
	"   -a, --audit \t show the audit status for each file\n" +
	"   -h, --help \t show this message\n" +
	"   -s, --sum \t show the sha-1 hash sum for each file\n" +
	""

func Run(args []string, cwd string) {
	opts := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'h', Long: "help", Value: help},
			{Short: 'a', Long: "audit", Value: audit},
			{Short: 's', Long: "sum", Value: sum},
		},
	}
	_, err := opts.ParseArguments(args)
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

	for file, entry := range idx.TrackedFiles {
		var fileAudit string
		if opts.Has(audit) {
			fileAudit = fmt.Sprintf("%v   ", entry.IsOk)
		}
		var fileSum string
		if opts.Has(sum) {
			fileSum = fmt.Sprintf("%x   ", entry.HashSum)
		}

		fmt.Printf("%s%s%s\n", fileAudit, fileSum, file)
	}
}
