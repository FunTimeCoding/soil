package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) subparse(ends []string) []*node.Node {
	var body []*node.Node
	var output *node.Node

	for t := p.current(); t != nil; t = p.current() {
		switch t.Kind {
		case constant.TokenKindText:
			output = p.openOutput(output, &body, t)
			text := positionedNode(p.next(), constant.NodeKindText)
			text.Text = t.Text
			output.Body = append(output.Body, text)
		case constant.TokenKindVariableBegin:
			output = p.openOutput(output, &body, t)
			p.next()
			printed := positionedNode(t, constant.NodeKindPrint)
			printed.Expression = p.tuple(false, p.conditional)
			p.expect(constant.TokenKindVariableEnd, "")
			output.Body = append(output.Body, printed)
		case constant.TokenKindBlockBegin:
			output = nil
			p.next()

			if p.endingAny(ends) {
				return body
			}

			body = append(body, p.statement()...)
			p.expect(constant.TokenKindBlockEnd, "")
		default:
			p.fail("unexpected token")
		}
	}

	return body
}
