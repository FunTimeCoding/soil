package jinja_parser

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"slices"
	"strings"
)

func (p *Parser) statement() []*node.Node {
	t := p.current()

	if t == nil || t.Kind != constant.TokenKindName {
		p.fail("tag name expected")
	}

	switch t.Text {
	case constant.TagIf:
		return []*node.Node{p.ifStatement()}
	case constant.TagFor:
		return []*node.Node{p.forStatement()}
	case constant.TagSet:
		return []*node.Node{p.setStatement()}
	case constant.TagMacro:
		return []*node.Node{p.macroStatement()}
	case constant.TagInclude:
		return []*node.Node{p.includeStatement()}
	case constant.TagImport:
		return []*node.Node{p.importStatement()}
	case constant.TagFrom:
		return []*node.Node{p.fromStatement()}
	case constant.TagDo:
		return []*node.Node{p.doStatement()}
	}

	if converter, salt := strings.CutPrefix(t.Text, constant.SaltImportPrefix); salt &&
		slices.Contains(constant.SaltImportConverters, converter) {
		return []*node.Node{p.saltImport(converter)}
	}

	if slices.Contains(constant.UnsupportedTags, t.Text) {
		p.fail(fmt.Sprintf("tag %s not supported", t.Text))
	}

	p.fail("unknown tag")

	return nil
}
