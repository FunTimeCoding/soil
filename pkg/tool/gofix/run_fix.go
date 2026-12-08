package gofix

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
)

func runFix(
	o *option.Fix,
	w *workspace.Workspace,
	r *output.Results,
) error {
	patterns := o.Patterns

	if len(patterns) == 0 {
		patterns = []string{goModConstant.AllPackages}
	}

	reported := o.Reported

	if reported == nil {
		listed, e := listReported(o.Root, w.Tags(o.Root), patterns)

		if e != nil {
			return e
		}

		reported = listed
	}

	if o.Full || resolve.CoversMainModule(patterns) {
		fixModule(o, patterns, reported, nil, w, r)

		return nil
	}

	loaded, fileSet := loadThrough(o.Root, patterns, w)
	snapshot := indexSnapshot(o, w)
	faces := face.FromSnapshot(snapshot, loaded)
	violations := FindViolations(loaded, reported, faces)

	if len(o.Scopes) > 0 {
		violations = containedViolations(
			o,
			patterns,
			reported,
			faces,
			fileSet,
			loaded,
			violations,
			snapshot,
			w,
			r,
		)
	}

	if len(violations) == 0 {
		return nil
	}

	if anyExported(violations) {
		targetedFix(o, patterns, reported, faces, violations, snapshot, w, r)

		return nil
	}

	applyNaming(fileSet, loaded, violations, o, w, r, nil)

	return nil
}
