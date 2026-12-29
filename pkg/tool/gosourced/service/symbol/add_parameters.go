package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
)

func (s *Service) AddParameters(
	x context.Context,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	dryRun bool,
) (*output.Results, error) {
	return s.transactAdditions(x, directory, additions, imports, nil, dryRun)
}
