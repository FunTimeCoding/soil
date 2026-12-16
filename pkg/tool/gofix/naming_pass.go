package gofix

import goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"

func (r *run) namingPass(
	patterns []string,
	directory string,
) {
	if len(patterns) == 0 {
		patterns = []string{goModConstant.AllPackages}
	}

	all, fileSet := r.remembered(directory, patterns)
	edits := findVariableNamingEdits(fileSet, all, r.results)

	if len(edits) == 0 {
		return
	}

	r.spliceEdits(fileSet, edits, directory)
}
