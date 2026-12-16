package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func newRun(
	w *workspace.Workspace,
	r *output.Results,
) *run {
	return &run{workspace: w, results: r}
}
