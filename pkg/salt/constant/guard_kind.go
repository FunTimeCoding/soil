package constant

type GuardKind int

const (
	GuardKindBranch GuardKind = iota
	GuardKindLoop
	GuardKindMacro
)
