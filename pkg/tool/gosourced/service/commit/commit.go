package commit

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/concurrent_write"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/sink"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"slices"
)

func (s *Service) commit(
	v *view.View,
	l *layer.Layer,
	directory string,
	roots []string,
	packagePaths []string,
	outs []*sink.Sink,
	r *output.Results,
) (*output.Results, error) {
	if !slices.ContainsFunc(
		outs,
		func(o *sink.Sink) bool {
			return !o.Empty()
		},
	) {
		return r, nil
	}
	s.commits.Lock()
	defer s.commits.Unlock()
	var graphs func() []*module_graph.Graph

	if len(packagePaths) > 0 {
		graphs = func() []*module_graph.Graph {
			var result []*module_graph.Graph

			for _, root := range roots {
				result = append(result, v.Snapshot(root).Graph())
			}

			return result
		}
	}

	l.BeforeCommit(s.beforeCommit)
	changed, e := l.Commit(concurrent_write.Guard(l.Roots(), graphs))

	if e != nil {
		return nil, e
	}

	if len(changed) == 0 {
		return r, nil
	}

	refused := output.NewResultsWithDirectory(directory)

	for _, path := range changed {
		refused.AddConcern(
			concern.NewFile(
				constant.ConcernConcurrentWrite,
				"changed since it was read - nothing written, run again",
				path,
				false,
			),
		)
	}

	return refused, nil
}
