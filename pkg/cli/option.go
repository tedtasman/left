package cli

import "fmt"

type OptionName struct {
	long  string
	short string
}

type OptionConfig struct {
	Description  string
	AcceptsValue bool
	NeedsValue   bool
	MultiValue   bool
	Required     bool
}

type Option struct {
	Name    *OptionName
	Config  *OptionConfig
	Present bool
	Value   string
}

type OptionSet map[string]*Option

func NewOptionSet() OptionSet {
	return make(OptionSet)
}

func (o OptionSet) Add(opt *Option) error {
	if _, exists := o[opt.Name.long]; exists {
		return fmt.Errorf("Duplicate option %s", opt.Name.long)
	}
	if _, exists := o[opt.Name.short]; exists {
		return fmt.Errorf("Duplicate option %s", opt.Name.short)
	}
	o[opt.Name.short] = opt
	o[opt.Name.long] = opt
	return nil
}

func (o OptionSet) Get(name string) (*Option, bool) {
	opt, ok := o[name]
	return opt, ok
}
