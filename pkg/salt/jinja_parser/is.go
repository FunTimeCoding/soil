package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) is(
	kind constant.TokenKind,
	text string,
) bool {
	return p.isAhead(0, kind, text)
}
