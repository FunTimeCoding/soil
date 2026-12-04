package constant

const (
	BlockBegin    = "{%"
	BlockEnd      = "%}"
	VariableBegin = "{{"
	VariableEnd   = "}}"
	CommentBegin  = "{#"
	CommentEnd    = "#}"
	TrimMarker    = "-"
	KeepMarker    = "+"
	Underscore    = '_'
	DecimalPoint  = '.'
	Backslash     = '\\'
	SingleQuote   = '\''
	DoubleQuote   = '"'
	LineBreak     = '\n'
)

var (
	Operators = []string{
		"//",
		"**",
		"==",
		"!=",
		">=",
		"<=",
		"+",
		"-",
		"/",
		"%",
		"*",
		"~",
		"[",
		"]",
		"(",
		")",
		"{",
		"}",
		"=",
		".",
		":",
		"|",
		",",
		";",
		"<",
		">",
	}
	OpeningBrackets = map[string]string{"(": ")", "[": "]", "{": "}"}
	Escapes         = map[rune]rune{
		'n':  '\n',
		't':  '\t',
		'r':  '\r',
		'\\': '\\',
		'\'': '\'',
		'"':  '"',
	}
)
