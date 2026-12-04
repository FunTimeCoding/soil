package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (p *Parser) compare() *expression.Expression {
	start := p.current()
	operands := []*expression.Expression{p.additive()}

	for {
		t := p.current()
		var operator string

		switch {
		case t == nil:
		case t.Kind == constant.TokenKindOperator &&
			constant.CompareOperands[t.Text] != "":
			operator = constant.CompareOperands[t.Text]
			p.next()
		case p.isName(constant.KeywordIn):
			operator = constant.OperandIn
			p.next()
		case p.isName(constant.KeywordNot) &&
			p.isAhead(1, constant.TokenKindName, constant.KeywordIn):
			operator = constant.OperandNotIn
			p.next()
			p.next()
		}

		if operator == "" {
			break
		}

		o := at(t, constant.ExpressionKindOperand, p.additive())
		o.Name = operator
		operands = append(operands, o)
	}

	if len(operands) == 1 {
		return operands[0]
	}

	return at(start, constant.ExpressionKindCompare, operands...)
}
