package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunConstantAliasFix(
	patterns []string,
	directory string,
	diff bool,
	r *output.Results,
) {
	n := newRun(workspace.New(diff, directory), r)
	n.aliasPass(patterns, directory, newAliasMode(false, defaultApplies, nil))
	n.finish()
}
