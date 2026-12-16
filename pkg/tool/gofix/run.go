package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

type run struct {
	workspace *workspace.Workspace
	results   *output.Results
}
