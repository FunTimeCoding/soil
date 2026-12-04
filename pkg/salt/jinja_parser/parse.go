package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) Parse() (result *node.Node, e error) {
	defer p.recovered(&e)
	result = node.New(constant.NodeKindTemplate, 1, 1)
	result.Body = p.subparse(nil)

	if p.current() != nil {
		p.fail("unexpected tag")
	}

	return result, nil
}
