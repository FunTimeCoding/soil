package jinja_parser

import "slices"

func (p *Parser) endingAny(ends []string) bool {
	return slices.ContainsFunc(ends, p.isName)
}
