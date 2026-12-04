package constant

type LiteralKind int

const (
	LiteralKindString LiteralKind = iota
	LiteralKindInteger
	LiteralKindFloat
	LiteralKindBoolean
	LiteralKindNone
)
