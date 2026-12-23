package ls

import (
	"crypto/sha1"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tedtasman/left/internal/left"
	"github.com/tedtasman/left/internal/target"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const (
	help uint = 1 << iota
	audit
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
	""

func Run(args []string, cwd string) {
	opts := &optionb.Group{
		Bools: []*optionb.BoolFlag{
			{Short: 'h', Long: "help", Value: help},
			{Short: 'a', Long: "audit", Value: audit},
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

	repo, err := left.OpenRepo(cwd)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer repo.Close()

	h := []byte("// this is the header text")
	header := &target.Header{
		Length:  len(h),
		HashSum: sha1.Sum(h),
	}

	idx, err := repo.LoadIndex(cwd, header)
	if err != nil {
		fmt.Printf("load index: %v", err)
		return
	}
	defer idx.Close()

	entries := make([]*left.Entry, len(idx.Entries))
	i := 0
	for _, entry := range idx.Entries {
		entries[i] = entry
		i++
	}

	slices.SortFunc(entries, func(a *left.Entry, b *left.Entry) int { return strings.Compare(a.Path, b.Path) })

	for _, entry := range entries {
		var fileAudit string
		if opts.Has(audit) {
			fileAudit = fmt.Sprintf("%v   ", entry.IsOk)
		}

		relPath, err := filepath.Rel(repo.RootPath, entry.Path)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("%s%s\n", fileAudit, relPath)
	}
}
