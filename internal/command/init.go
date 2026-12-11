package command

import "fmt"

type InitCommand struct {
	LicenseKind string
}

func toInitCommand(ip *input) (*InitCommand, error) {

	force := &boolArgument{
		value: false,
	}

	boolFlags := map[string]*boolArgument{
		"force": force,
		"f":     force,
	}

	cfg := &config{
		boolFlags: boolFlags,
	}

	err := cfg.parseArgs(ip)
	if err != nil {
		return nil, err
	}

	if cfg.boolFlags["force"].value {
		fmt.Println("Forcing!")
	}
	return nil, nil
}

func (ic *InitCommand) Execute() {

}
