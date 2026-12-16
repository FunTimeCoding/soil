package gofix

import (
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"go/token"
	"golang.org/x/tools/go/packages"
)

func (r *run) applyNaming(
	fileSet *token.FileSet,
	all []*packages.Package,
	violations []Violation,
	o *option.Fix,
	covered map[string]bool,
) {
	reached, okay := reachReplacing(
		o,
		r.workspace.Layer().Trees(),
		violations,
		r.results,
	)

	if !okay {
		return
	}

	edits := BuildAllEdits(fileSet, all, violations, r.results)
	r.spliceEdits(fileSet, edits, o.Root)
	r.identityMoves(fileSet, all, violations)
	loaded := BuildLoadedFiles(all)

	for f := range covered {
		loaded[f] = true
	}

	r.referencesPass(violations, loaded, o.Root)

	for _, m := range reached {
		r.spliceEdits(m.fileSet, m.edits, m.directory)

		for _, c := range m.concerns {
			r.results.AddConcern(c)
		}
	}
}
