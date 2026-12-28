// This file is part of Left.
// 
// Left is free software: you can redistribute it and/or modify it under the terms of the GNU
// General Public License as published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
// 
// Left is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without
// even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU
// General Public License for more details.
// 
// You should have received a copy of the GNU General Public License along with Left. If not,
// see <https://www.gnu.org/licenses/>. 

package ls

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tedtasman/left/internal/left"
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

	entries := make([]*left.Entry, len(instance.Index.Entries))
	i := 0
	for _, entry := range instance.Index.Entries {
		entries[i] = entry
		i++
	}

	slices.SortFunc(entries, func(a *left.Entry, b *left.Entry) int { return strings.Compare(a.AbsPath, b.AbsPath) })

	for _, entry := range entries {
		var fileAudit string
		if opts.Has(audit) {
			fileAudit = fmt.Sprintf("%v   ", entry.IsOk)
		}

		relPath, err := filepath.Rel(instance.Repo.RootPath, entry.AbsPath)
		if err != nil {
			return err
		}

		fmt.Printf("%s%s\n", fileAudit, relPath)
	}
	return nil
}
