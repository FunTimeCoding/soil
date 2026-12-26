package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
)

func (s *Service) AddParameters(
	x context.Context,
	directory string,
	additions []*addition.Parameter,
	imports []string,
	dryRun bool,
) (*output.Results, error) {
	var paths []string

	for _, a := range additions {
		paths = append(paths, a.PackagePath)
	}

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
			return s.addParametersBody(v, d, additions, imports, out)
		},
	)
}
