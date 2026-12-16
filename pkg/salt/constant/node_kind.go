package constant

type NodeKind int

const (
	NodeKindTemplate NodeKind = iota
	NodeKindOutput
	NodeKindText
	NodeKindPrint
	NodeKindConditional
	NodeKindLoop
	NodeKindAssignment
	NodeKindMacro
	NodeKindInclude
	NodeKindImport
	NodeKindSelectiveImport
	NodeKindExpressionStatement
	NodeKindSaltImport
)
