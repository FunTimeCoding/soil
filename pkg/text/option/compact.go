package option

func Compact() *Whitespace {
	result := New()
	result.TrailingNewline = false
	result.AllowedBlankLines = 0

	return result
}
