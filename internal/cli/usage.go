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
