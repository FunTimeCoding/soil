package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"slices"
)

func (s *Service) PropagateParameters(
	x context.Context,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	scope *package_scope.Scope,
	dryRun bool,
) (*output.Results, error) {
	for _, a := range additions {
		if !slices.Contains(a.Arguments(), a.Parameter) {
			a.WithAlternatives(append(a.Alternatives, a.Parameter)...)
		}
	}

	return s.transactAdditions(x, directory, additions, imports, scope, dryRun)
}
