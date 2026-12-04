package constant

type ExpressionKind int

const (
	ExpressionKindName ExpressionKind = iota
	ExpressionKindConstant
	ExpressionKindGetattr
	ExpressionKindGetitem
	ExpressionKindSlice
	ExpressionKindCall
	ExpressionKindFilter
	ExpressionKindTest
	ExpressionKindCompare
	ExpressionKindOperand
	ExpressionKindAnd
	ExpressionKindOr
	ExpressionKindNot
	ExpressionKindList
	ExpressionKindTuple
	ExpressionKindDict
	ExpressionKindPair
	ExpressionKindConcatenate
	ExpressionKindAdd
	ExpressionKindSub
	ExpressionKindMul
	ExpressionKindDiv
	ExpressionKindFloorDiv
	ExpressionKindMod
	ExpressionKindPow
	ExpressionKindNeg
	ExpressionKindPositive
	ExpressionKindCondExpr
	ExpressionKindKeyword
)
