package jinja_lexer

func (l *Lexer) hasMarker(
	position int,
	marker string,
) bool {
	for i, r := range []rune(marker) {
		if position+i >= len(l.source) || l.source[position+i] != r {
			return false
		}
	}

	return true
}
