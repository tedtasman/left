package command

import (
	"fmt"
)

type Command interface {
	Execute()
}

func New(args []string) (Command, error) {
	input := newInput(args)
	err := changeDirectory(input)
	if err != nil {
		return nil, err
	}

	name := input.current()
	if name == "" {
		return nil, fmt.Errorf("No command received")
	}

	input.step()
	switch name {
	case "init":
		return toInitCommand(input)
	}
	return nil, fmt.Errorf("Did not recognize command %s", name)
}

// not implemented
func changeDirectory(input *input) error {
	return nil
}
