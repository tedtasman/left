package cli

type argType int

const (
	shortFlagArg argType = iota
	longFlagArg
	terminalFlagArg
	positionalArg
)
