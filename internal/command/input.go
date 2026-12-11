package command

type input struct {
	args []string
}

func newInput(args []string) *input {
	return &input{args}
}

func (ip *input) moreArgs() bool {
	return len(ip.args) > 0
}

func (ip *input) current() string {
	return ip.args[0]
}

func (ip *input) next() (string, bool) {
	if len(ip.args) > 1 {
		return ip.args[1], true
	}
	return "", false
}

func (ip *input) step() *input {
	if !ip.moreArgs() {
		return ip
	}
	ip.args = ip.args[1:]
	return ip
}
