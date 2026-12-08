package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/naming"
)

func (s *Service) NameParameters(
	x context.Context,
	directory string,
	request *naming.Request,
	dryRun bool,
) (*output.Results, error) {
	paths := s.scopePaths(s.workspace.Refresh(), directory, request.PackagePath)

	return s.commit.Transact(
		x,
		directory,
		paths,
		dryRun,
		func(
			v *view.View,
			d string,
			out *sink.Sink,
		) (*output.Results, error) {
			return s.nameParametersThrough(v, d, request, paths, out)
		},
	)
}
