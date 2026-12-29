package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
)

func (s *Service) addParametersBody(
	v *view.View,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	scope *package_scope.Scope,
	out *change_sink.Sink,
) (*output.Results, error) {
	plan, r, e := s.planAdditions(v, directory, additions, imports, scope)

	if e != nil {
		return nil, e
	}

	if commit.HasUnfixed(r) {
		return r, nil
	}

	decorations := syntax_decoration.NewSet()
	e = applyAdditions(plan.Set, decorations, plan.Targets, plan.Calls, r)

	if e != nil {
		return nil, e
	}

	e = syntax_decoration.Restore(
		decorations,
		resolve.NewNames(plan.All),
		nil,
		out,
	)

	if e != nil {
		return nil, e
	}

	return r, nil
}
