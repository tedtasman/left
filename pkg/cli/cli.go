package cli

type Factory func(args []string) (Command, error)
type Usage func() string

type Entry struct {
	Name    string
	Factory Factory
	Usage   Usage
}

type Cli map[string]*Entry

func New() Cli {
	return make(Cli)
}

func (c Cli) AddCommand(entry *Entry) {
	c[entry.Name] = entry
}
