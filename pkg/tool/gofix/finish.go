package gofix

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/gofix/constant"
)

func (r *run) finish() {
	if r.workspace.Stacked() {
		return
	}

	if r.workspace.Diff() {
		PrintChanges(r.workspace.Changes())

		return
	}

	changed, e := r.workspace.Commit()
	errors.PanicOnError(e)

	if len(changed) == 0 {
		return
	}

	for _, c := range r.results.Entries {
		c.Fixed = false
	}

	for _, path := range changed {
		r.results.AddConcern(
			concern.NewFile(
				constant.ConcernConcurrentWrite,
				"changed since it was read - nothing written, run again",
				path,
				false,
			),
		)
	}
}
