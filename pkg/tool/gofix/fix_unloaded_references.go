package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func FixUnloadedReferences(
	violations []Violation,
	loadedFiles map[string]bool,
	directory string,
	r *output.Results,
) {
	n := newRun(workspace.New(false, directory), r)
	n.referencesPass(violations, loadedFiles, directory)
	n.finish()
}
