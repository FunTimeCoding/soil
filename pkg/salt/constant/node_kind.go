package constant

type NodeKind int

const (
	NodeKindTemplate NodeKind = iota
	NodeKindOutput
	NodeKindText
	NodeKindPrint
	NodeKindIf
	NodeKindFor
	NodeKindAssign
	NodeKindMacro
	NodeKindInclude
	NodeKindImport
	NodeKindFromImport
	NodeKindExpressionStatement
	NodeKindSaltImport
)
