package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (p *Parser) saltImport(converter string) *node.Node {
	result := p.importStatement()
	result.Kind = constant.NodeKindSaltImport
	result.Converter = converter

	return result
}
