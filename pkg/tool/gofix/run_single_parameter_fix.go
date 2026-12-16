package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunSingleParameterFix(
	patterns []string,
	directory string,
	diff bool,
	r *output.Results,
) {
	n := newRun(workspace.New(diff, directory), r)
	n.parameterPass(patterns, directory)
	n.finish()
}
