package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) ifStatement() *node.Node {
	result := nodeAt(
		p.expect(constant.TokenKindName, constant.TagIf),
		constant.NodeKindIf,
	)
	branch := result

	for {
		branch.Condition = p.tuple(false, p.or)
		branch.Body = p.statements(
			false,
			constant.TagElif,
			constant.TagElse,
			constant.TagEndIf,
		)
		end := p.next()

		switch end.Text {
		case constant.TagElif:
			branch = nodeAt(p.current(), constant.NodeKindIf)
			result.Alternatives = append(result.Alternatives, branch)

			continue
		case constant.TagElse:
			result.Otherwise = p.statements(true, constant.TagEndIf)
		}

		return result
	}
}
