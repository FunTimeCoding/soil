package evaluator_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/jinja_lexer"
	"github.com/funtimecoding/soil/pkg/salt/jinja_parser"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (s *Tester) expression(text string) *expression.Expression {
	s.t.Helper()
	tokens, e := jinja_lexer.New(
		join.Space(constant.VariableBegin, text, constant.VariableEnd),
	).Tokens()
	assert.FatalOnError(s.t, e)
	template, f := jinja_parser.New(tokens).Parse()
	assert.FatalOnError(s.t, f)
	var result *expression.Expression
	var walk func([]*node.Node)
	walk = func(nodes []*node.Node) {
		for _, n := range nodes {
			if n.Kind == constant.NodeKindPrint && result == nil {
				result = n.Expression
			}

			walk(n.Body)
		}
	}
	walk(template.Body)

	return result
}
