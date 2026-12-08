package jinja_parser

import "slices"

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) tupleEnd(ends []string) bool {
	if p.current() == nil ||
		p.is(constant.TokenKindVariableEnd, "") ||
		p.is(constant.TokenKindBlockEnd, "") ||
		p.isOperator(constant.ParenClose) {
		return true
	}

	return slices.ContainsFunc(ends, p.isName)
}
