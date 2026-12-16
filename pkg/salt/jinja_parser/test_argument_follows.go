package jinja_parser

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (p *Parser) testArgumentFollows() bool {
	t := p.current()

	if t == nil {
		return false
	}

	switch t.Kind {
	case constant.TokenKindName:
		return !p.isName(constant.KeywordAlternative) &&
			!p.isName(constant.KeywordDisjunction) &&
			!p.isName(constant.KeywordConjunction)
	case constant.TokenKindString,
		constant.TokenKindInteger,
		constant.TokenKindFloat:

		return true
	case constant.TokenKindOperator:
		return p.isOperator(constant.ParenOpen) ||
			p.isOperator(constant.BracketOpen) ||
			p.isOperator(constant.BraceOpen)
	}

	return false
}
