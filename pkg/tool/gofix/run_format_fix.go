package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunFormatFix(
	patterns []string,
	directory string,
	diff bool,
	r *output.Results,
) {
	n := newRun(workspace.New(diff, directory), r)
	n.formatPass(patterns, directory)
	n.finish()
}
