package option

func New() *Whitespace {
	return &Whitespace{TrailingNewline: true, AllowedBlankLines: 1}
}
