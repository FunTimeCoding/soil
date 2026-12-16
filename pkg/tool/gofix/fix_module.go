package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
)

func (r *run) fixModule(
	o *option.Fix,
	patterns []string,
	reported map[string]bool,
	faces *face.Set,
) {
	all, fileSet := r.remembered(o.Root, resolve.WithMainModule(patterns))

	if faces == nil {
		faces = face.NewWithIndex(r.indexSnapshot(o), all)
	}

	violations := FindViolations(all, reported, faces)

	if len(violations) > 0 {
		r.applyNaming(fileSet, all, violations, o, nil)
	}
}
