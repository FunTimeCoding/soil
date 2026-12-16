package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) conditionalStatement() *node.Node {
	result := positionedNode(
		p.expect(constant.TokenKindName, constant.TagConditional),
		constant.NodeKindConditional,
	)
	branch := result

	for {
		branch.Condition = p.tuple(false, p.or)
		branch.Body = p.statements(
			false,
			constant.TagAlternativeCondition,
			constant.TagAlternative,
			constant.TagConditionalEnd,
		)
		end := p.next()

		switch end.Text {
		case constant.TagAlternativeCondition:
			branch = positionedNode(p.current(), constant.NodeKindConditional)
			result.Alternatives = append(result.Alternatives, branch)

			continue
		case constant.TagAlternative:
			result.Otherwise = p.statements(true, constant.TagConditionalEnd)
		}

		return result
	}
}
