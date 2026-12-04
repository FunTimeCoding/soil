package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) isAhead(
	offset int,
	kind constant.TokenKind,
	text string,
) bool {
	t := p.ahead(offset)

	return t != nil && t.Kind == kind && (text == "" || t.Text == text)
}
