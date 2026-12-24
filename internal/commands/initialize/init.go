package initialize

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tedtasman/left/internal/left"
	"github.com/tedtasman/left/internal/target"
	"github.com/tedtasman/optionb/pkg/optionb"
)

const EDITOR_VAR = "EDITOR"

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

	if len(rest) == 0 {
		err = execute(opts, cwd, ".")
	} else {
		err = execute(opts, cwd, rest[0])
	}
	if err != nil {
		fmt.Println(err)
	}
}

func execute(opts *optionb.Group, cwd string, path string) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}

	editor, ok := os.LookupEnv("EDITOR")
	if !ok {
		return fmt.Errorf("No text editor to use. Set $EDITOR")
	}

	f, err := os.CreateTemp(path, "tmpfile-")
	if err != nil {
		return err
	}
	defer f.Close()
	defer os.Remove(f.Name())

	editor, args, _ := strings.Cut(editor, " ")
	cmd := exec.Command(editor, args, f.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		return err
	}

	err = cmd.Wait()
	if err != nil {
		return err
	}

	contents, err := os.ReadFile(f.Name())
	if err != nil {
		return err
	}

	header := &target.Header{
		Text: strings.Trim(string(contents), "\n"),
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
