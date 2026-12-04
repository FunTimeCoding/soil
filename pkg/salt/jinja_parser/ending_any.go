package jinja_parser

func (p *Parser) endingAny(ends []string) bool {
	for _, e := range ends {
		if p.isName(e) {
			return true
		}
	}

	return false
}
