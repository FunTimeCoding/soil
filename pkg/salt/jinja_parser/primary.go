package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"strings"
)

func (p *Parser) primary() *expression.Expression {
	t := p.current()

	switch {
	case t == nil:
		p.fail("expected an expression")
	case t.Kind == constant.TokenKindName:
		return p.name()
	case t.Kind == constant.TokenKindString:
		var b strings.Builder

		for p.is(constant.TokenKindString, "") {
			b.WriteString(p.next().Text)
		}

		return literal(t, constant.LiteralKindString, b.String())
	case t.Kind == constant.TokenKindInteger:
		p.next()

		return literal(t, constant.LiteralKindInteger, numeric(t.Text))
	case t.Kind == constant.TokenKindFloat:
		p.next()

		return literal(t, constant.LiteralKindFloat, numeric(t.Text))
	case p.isOperator(constant.ParenOpen):
		p.next()
		result := p.tuple(true, p.conditional)
		p.expect(constant.TokenKindOperator, constant.ParenClose)

		return result
	case p.isOperator(constant.BracketOpen):
		return p.list()
	case p.isOperator(constant.BraceOpen):
		return p.dict()
	}

	p.fail("unexpected token")

	return nil
}
