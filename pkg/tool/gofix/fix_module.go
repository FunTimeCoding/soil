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
	all, fileSet := r.remembered(o.Root, resolve.IncludeMainModule(patterns))

	if faces == nil {
		faces = face.New(all, face.WithIndex(r.indexSnapshot(o)))
	}

	violations := FindViolations(all, reported, faces)

	if len(violations) > 0 {
		r.applyNaming(fileSet, all, violations, o, nil)
	}
}
