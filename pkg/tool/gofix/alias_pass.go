package gofix

import goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"

func (r *run) aliasPass(
	patterns []string,
	directory string,
	m *aliasMode,
) {
	if len(patterns) == 0 {
		patterns = []string{goModConstant.AllPackages}
	}

	all, fileSet := r.remembered(directory, patterns)
	edits, handled := findImportAliasSuggestions(fileSet, all, m, r.results)
	edits = append(
		edits,
		findImportAliasEdits(fileSet, all, handled, r.results)...,
	)

	if len(edits) == 0 {
		return
	}

	r.spliceEdits(fileSet, edits, directory)
}
