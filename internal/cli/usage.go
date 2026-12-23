package cli

import (
	"github.com/tedtasman/left/internal/commands/audit"
	"github.com/tedtasman/left/internal/commands/initialize"
	"github.com/tedtasman/left/internal/commands/ls"
)

// Command synopsis for 'left'.
const usage = "" +
	"usage: left [-v | --version] [-h | --help] [-C <path>] <command> [<args>]\n" +
	"\n"

// Command synopsis for 'left' with subcommands described.
const fullUsage = usage +
	"Left Commands:\n" +
	// sorted alphabetically
	"  audit\t" + audit.Description +
	"  init\t" + initialize.Description +
	"  ls\t" + ls.Description +
	""
