package jinja_parser

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"strings"
)

func (p *Parser) statements(
	dropEnd bool,
	ends ...string,
) []*node.Node {
	if p.isOperator(constant.ColonSign) {
		p.next()
	}

	p.expect(constant.TokenKindBlockEnd, "")
	result := p.subparse(ends)

	if p.current() == nil {
		p.fail(fmt.Sprintf("expected %s", strings.Join(ends, " or ")))
	}

	if dropEnd {
		p.next()
	}

	return result
}
