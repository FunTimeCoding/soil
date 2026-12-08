package gocheck

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	lintConstant "github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/concurrent_write"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/types/check_result"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
)

func finishStack(
	o *option.Check,
	top *layer.Layer,
	result *check_result.Result,
) {
	changes := top.Changes()

	if len(changes) == 0 {
		return
	}

	if !o.Fix {
		result.Changes = changes

		return
	}

	o.CommitLock.Lock()
	defer o.CommitLock.Unlock()
	top.BeforeCommit(o.BeforeCommit)
	refused, e := top.Commit(
		concurrent_write.Guard(
			top.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(top.Trees(), top.Roots()...)
			},
		),
	)
	errors.PanicOnError(e)

	if len(refused) == 0 {
		return
	}

	r := output.NewResultsWithDirectory(o.Root)
	r.Header = lint.HeaderLine(constant.Identity.Name(), o.Root, "")

	for _, path := range refused {
		r.AddConcern(
			concern.NewFile(
				lintConstant.ConcurrentWriteKey,
				lintConstant.ConcurrentWriteText,
				path,
				false,
			),
		)
	}

	result.Sections = append(result.Sections, r)
}
