package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func RunCollisionAliasFix(
	patterns []string,
	directory string,
	ours []string,
	diff bool,
	r *output.Results,
) {
	n := newRun(workspace.New(diff, directory), r)
	n.aliasPass(patterns, directory, newAliasMode(false, appliesWhole, ours))
	n.finish()
}
