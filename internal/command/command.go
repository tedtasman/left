package command

import mapset "github.com/deckarep/golang-set/v3"

type Command struct {
	Directory   string
	LicenseName string
	Flags       mapset.Set[Flag]
	Globs       []string
}
