package command

import "fmt"

type flag struct {
	short rune
	long  string
}

type argType int

const (
	shortFlagArg argType = iota
	longFlagArg
	terminalFlagArg
	positionalArg
)

type stringArgument struct {
	value string
}
type boolArgument struct {
	value bool
}

func (ba *boolArgument) set() {
	ba.value = true
}

func (sa *stringArgument) set(ip *input) bool {
	next, ok := ip.next()
	if ok {
		sa.value = next
		return true
	}
	return false
}

type config struct {
	boolFlags   map[string]*boolArgument
	stringFlags map[string]*stringArgument
	positional  []string
}

func getArgType(arg string) argType {
	if len(arg) < 2 || arg[0] != '-' {
		return positionalArg
	} else if arg[1] == '-' {
		if len(arg) > 2 {
			return longFlagArg
		} else {
			return terminalFlagArg
		}
	} else {
		return shortFlagArg
	}
}

func (c *config) parseArgs(ip *input) error {
	for ip.moreArgs() {
		currentType := getArgType(ip.current())
		switch currentType {
		case shortFlagArg:
			err := c.consumeMultiFlag(ip)
			if err != nil {
				return err
			}
		case longFlagArg:
			err := c.handleFlag(ip.current()[2:], ip)
			if err != nil {
				return err
			}
		case terminalFlagArg:
			ip.step()
			return nil
		case positionalArg:
			return nil
		}
	}

	return nil
}

func (c *config) getBoolArg(flag string) *boolArgument {
	arg, ok := c.boolFlags[flag]
	if !ok {
		return nil
	}
	return arg
}

func (c *config) getStringArg(flag string) *stringArgument {
	arg, ok := c.stringFlags[flag]
	if !ok {
		return nil
	}
	return arg
}

func (c *config) handleFlag(flag string, ip *input) error {
	boolArg := c.getBoolArg(flag)
	if boolArg != nil {
		boolArg.value = true
		ip.step()
		return nil
	}

	stringArg := c.getStringArg(flag)
	if stringArg == nil {
		return fmt.Errorf("Unknown flag %s", flag)
	}
	value, exists := ip.next()
	if !exists {
		return fmt.Errorf("Expected value after flag %s", flag)
	}
	stringArg.value = value

	ip.step().step()
	return nil
}

func (c *config) consumeMultiFlag(ip *input) error {
	// all but last of group must be bool
	allButLast := ip.current()[1 : len(ip.current())-1]
	for _, char := range allButLast {
		boolArg := c.getBoolArg(string(char))
		if boolArg == nil {
			return fmt.Errorf("Cannot parse flag %c", char)
		}
		boolArg.value = true
	}

	lastChar := ip.current()[len(ip.current())-1]
	return c.handleFlag(string(lastChar), ip)
}
