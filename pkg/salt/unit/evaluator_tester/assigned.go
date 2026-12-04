package evaluator_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/guard_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func (s *Tester) Assigned(name string) []string {
	s.t.Helper()
	var result []string

	for _, line := range strings.Split(
		strings.TrimSpace(fixture.Read(systemConstant.SaltPath, "evaluator", name)),
		"\n",
	) {
		identifier, text, _ := strings.Cut(line, " ")
		assignment, query, _ := strings.Cut(text, " ; ")
		variable, assigned, _ := strings.Cut(assignment, " = ")
		e := guard_evaluator.New(minion.New(identifier, s.facts))
		e.Assign(variable, e.Value(s.expression(assigned)))
		result = append(
			result,
			join.Empty(text, " => ", e.Value(s.expression(query)).String()),
		)
	}

	return result
}
