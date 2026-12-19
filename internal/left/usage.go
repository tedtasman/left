package left

import (
	"github.com/tedtasman/left/internal/commands/add"
	"github.com/tedtasman/left/internal/commands/initialize"
)

// Command synopsis for 'left'.
const usage = "" +
	"usage: left [-v | --version] [-h | --help] [-C <path>] <command> [<args>]\n" +
	"\n"

// Command synopsis for 'left' with subcommands described.
const fullUsage = usage +
	"Left Commands:\n" +
	// sorted alphabetically
	"   add\t" + add.Description +
	"   init\t" + initialize.Description +
	""
