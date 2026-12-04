package constant

const (
	KeywordAnd       = "and"
	KeywordOr        = "or"
	KeywordNot       = "not"
	KeywordIn        = "in"
	KeywordIs        = "is"
	KeywordIf        = "if"
	KeywordElse      = "else"
	OperandIn        = "in"
	OperandNotIn     = "notin"
	AttributeDot     = "."
	FilterPipe       = "|"
	ConcatenateTilde = "~"
	CommaSign        = ","
	ColonSign        = ":"
	AssignSign       = "="
	StarSign         = "*"
	DoubleStar       = "**"
	ParenOpen        = "("
	ParenClose       = ")"
	BracketOpen      = "["
	BracketClose     = "]"
	BraceOpen        = "{"
	BraceClose       = "}"
	PlusSign         = "+"
	MinusSign        = "-"
	TrueLower        = "true"
	TrueTitle        = "True"
	FalseLower       = "false"
	FalseTitle       = "False"
	NoneLower        = "none"
	NoneTitle        = "None"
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
		ExpressionKindAnd:         KeywordAnd,
		ExpressionKindOr:          KeywordOr,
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
