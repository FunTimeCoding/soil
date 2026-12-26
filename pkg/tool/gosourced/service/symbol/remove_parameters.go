package symbol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/removal"
)

func (s *Service) RemoveParameters(
	x context.Context,
	directory string,
	removals []*removal.Parameter,
	dryRun bool,
) (*output.Results, error) {
	var paths []string

	for _, p := range removals {
		paths = append(paths, p.PackagePath)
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
			return s.removeParametersBody(v, d, removals, out)
		},
	)
}
