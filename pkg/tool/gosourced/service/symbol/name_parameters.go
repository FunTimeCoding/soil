package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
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
		constant.CompilingTree,
		dryRun,
		func(
			v *view.View,
			d string,
			out *change_sink.Sink,
		) (*output.Results, error) {
			return s.nameParametersBody(v, d, request, paths, out)
		},
	)
}
