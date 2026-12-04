package jinja_lexer

func New(source string) *Lexer {
	return &Lexer{source: []rune(source), line: 1, column: 1}
}
