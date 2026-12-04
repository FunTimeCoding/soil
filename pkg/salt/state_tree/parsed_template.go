package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/jinja_lexer"
	"github.com/funtimecoding/soil/pkg/salt/jinja_parser"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (t *Tree) parsedTemplate(
	name string,
	text string,
) *node.Node {
	tokens, e := jinja_lexer.New(text).Tokens()

	if e != nil {
		t.unparsed[name] = e.Error()

		return nil
	}

	result, f := jinja_parser.New(tokens).Parse()

	if f != nil {
		t.unparsed[name] = f.Error()

		return nil
	}

	return result
}
