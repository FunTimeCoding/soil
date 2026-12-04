package evaluator_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/jinja_lexer"
	"github.com/funtimecoding/soil/pkg/salt/jinja_parser"
	"github.com/funtimecoding/soil/pkg/salt/state_reader"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) Fired(
	name string,
	identifier string,
) []string {
	s.t.Helper()
	tokens, e := jinja_lexer.New(
		fixture.Read(systemConstant.SaltPath, "evaluator", name),
	).Tokens()
	assert.FatalOnError(s.t, e)
	template, f := jinja_parser.New(tokens).Parse()
	assert.FatalOnError(s.t, f)
	edges := state_reader.New().Read(template)
	result := template_evaluator.New(
		minion.New(identifier, s.facts),
	).Evaluate(template)
	lines := []string{join.Space("file", failureWord(result.Failure))}

	for _, x := range edges {
		if x.Kind != constant.EdgeKindState && x.Kind != constant.EdgeKindInclude {
			continue
		}

		lines = append(
			lines,
			join.Space(edgeWord(x.Kind), x.Target, truthWord(result.Fires(x))),
		)
	}

	return lines
}
