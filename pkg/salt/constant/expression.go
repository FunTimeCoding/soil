package constant

const (
	KeywordConjunction   = "and"
	KeywordDisjunction   = "or"
	KeywordNegation      = "not"
	KeywordMembership    = "in"
	KeywordTest          = "is"
	KeywordConditional   = "if"
	KeywordAlternative   = "else"
	OperandMembership    = "in"
	OperandNonMembership = "notin"
	AttributeDot         = "."
	FilterPipe           = "|"
	ConcatenateTilde     = "~"
	CommaSign            = ","
	ColonSign            = ":"
	AssignSign           = "="
	StarSign             = "*"
	DoubleStar           = "**"
	ParenOpen            = "("
	ParenClose           = ")"
	BracketOpen          = "["
	BracketClose         = "]"
	BraceOpen            = "{"
	BraceClose           = "}"
	PlusSign             = "+"
	MinusSign            = "-"
	TrueLower            = "true"
	TrueTitle            = "True"
	FalseLower           = "false"
	FalseTitle           = "False"
	NoneLower            = "none"
	NoneTitle            = "None"
)

var (
	CompareOperands = map[string]string{
		"==": "eq",
		"!=": "ne",
		">":  "gt",
		">=": "gteq",
		"<":  "lt",
		"<=": "lteq",
	}
	InfixOperators = map[ExpressionKind]string{
		ExpressionKindAnd:         KeywordConjunction,
		ExpressionKindOr:          KeywordDisjunction,
		ExpressionKindConcatenate: ConcatenateTilde,
		ExpressionKindAdd:         PlusSign,
		ExpressionKindSub:         MinusSign,
		ExpressionKindMul:         StarSign,
		ExpressionKindDiv:         "/",
		ExpressionKindFloorDiv:    "//",
		ExpressionKindMod:         "%",
		ExpressionKindPow:         DoubleStar,
	}
	AdditiveKinds = map[string]ExpressionKind{
		"+": ExpressionKindAdd,
		"-": ExpressionKindSub,
	}
	MultiplicativeKinds = map[string]ExpressionKind{
		"*":  ExpressionKindMul,
		"/":  ExpressionKindDiv,
		"//": ExpressionKindFloorDiv,
		"%":  ExpressionKindMod,
	}
)
