package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (p *Parser) dottedName() string {
	result := p.expect(constant.TokenKindName, "").Text

	for p.isOperator(constant.AttributeDot) {
		p.next()
		result = join.Empty(
			result,
			constant.AttributeDot,
			p.expect(constant.TokenKindName, "").Text,
		)
	}

	return result
}
