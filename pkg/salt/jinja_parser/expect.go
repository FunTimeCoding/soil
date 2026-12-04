package jinja_parser

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
)

func (p *Parser) expect(
	kind constant.TokenKind,
	text string,
) *token.Token {
	if !p.is(kind, text) {
		if text == "" {
			text = constant.TokenKindDescriptions[kind]
		}

		p.fail(fmt.Sprintf("expected %q", text))
	}

	return p.next()
}
