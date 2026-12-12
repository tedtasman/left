package cli

type template struct {
	opts *OptionSet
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

// func (t *template) parseArgs(ip *input) error {
// 	for ip.moreArgs() {
// 		currentType := getArgType(ip.current())
// 		switch currentType {
// 		case shortFlagArg:
// 			err := t.consumeMultiFlag(ip)
// 			if err != nil {
// 				return err
// 			}
// 		case longFlagArg:
// 			err := t.handleFlag(ip.current()[2:], ip)
// 			if err != nil {
// 				return err
// 			}
// 		case terminalFlagArg:
// 			ip.step()
// 			return nil
// 		case positionalArg:
// 			return nil
// 		}
// 	}

// 	return nil
// }

// func (t *template) getBoolArg(flag string) *boolOption {
// 	arg, ok := t.boolOptions[flag]
// 	if !ok {
// 		return nil
// 	}
// 	return arg
// }

// func (t *template) getStringArg(flag string) *stringOption {
// 	arg, ok := t.stringOptions[flag]
// 	if !ok {
// 		return nil
// 	}
// 	return arg
// }

// func (t *template) handleFlag(flag string, ip *input) error {
// 	boolArg := t.getBoolArg(flag)
// 	if boolArg != nil {
// 		boolArg.value = true
// 		ip.step()
// 		return nil
// 	}

// 	stringArg := t.getStringArg(flag)
// 	if stringArg == nil {
// 		return fmt.Errorf("Unknown flag %s", flag)
// 	}
// 	value, exists := ip.next()
// 	if !exists {
// 		return fmt.Errorf("Expected value after flag %s", flag)
// 	}
// 	stringArg.value = value

// 	ip.step().step()
// 	return nil
// }

// func (t *template) consumeMultiFlag(ip *input) error {
// 	// all but last of group must be bool
// 	allButLast := ip.current()[1 : len(ip.current())-1]
// 	for _, char := range allButLast {
// 		boolArg := t.getBoolArg(string(char))
// 		if boolArg == nil {
// 			return fmt.Errorf("Cannot parse flag %c", char)
// 		}
// 		boolArg.value = true
// 	}

// 	lastChar := ip.current()[len(ip.current())-1]
// 	return t.handleFlag(string(lastChar), ip)
// }
