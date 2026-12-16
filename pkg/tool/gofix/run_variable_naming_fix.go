package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunVariableNamingFix(
	patterns []string,
	directory string,
	diff bool,
	r *output.Results,
) {
	n := newRun(workspace.New(diff, directory), r)
	n.namingPass(patterns, directory)
	n.finish()
}
