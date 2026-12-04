package constant

type TokenKind int

const (
	TokenKindText TokenKind = iota
	TokenKindBlockBegin
	TokenKindBlockEnd
	TokenKindVariableBegin
	TokenKindVariableEnd
	TokenKindName
	TokenKindString
	TokenKindInteger
	TokenKindFloat
	TokenKindOperator
)

var TokenKindDescriptions = map[TokenKind]string{
	TokenKindText:          "text",
	TokenKindBlockBegin:    BlockBegin,
	TokenKindBlockEnd:      BlockEnd,
	TokenKindVariableBegin: VariableBegin,
	TokenKindVariableEnd:   VariableEnd,
	TokenKindName:          "name",
	TokenKindString:        "string",
	TokenKindInteger:       "integer",
	TokenKindFloat:         "float",
	TokenKindOperator:      "operator",
}
