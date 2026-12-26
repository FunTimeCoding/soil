package gofix

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
)

func (r *run) runFix(o *option.Fix) error {
	patterns := o.Patterns

	if len(patterns) == 0 {
		patterns = []string{goModConstant.AllPackages}
	}

	reported := o.Reported

	if reported == nil {
		listed, e := listReported(o.Root, r.workspace.Tags(o.Root), patterns)

		if e != nil {
			return e
		}

		reported = listed
	}

	if o.Full || resolve.CoversMainModule(patterns) {
		r.fixModule(o, patterns, reported, nil)

		return nil
	}

	loaded, fileSet := r.remembered(o.Root, patterns)
	snapshot := r.indexSnapshot(o)
	faces := face.New(loaded, face.WithWorkspace(snapshot))
	violations := FindViolations(loaded, reported, faces)

	if len(o.Scopes) > 0 {
		violations = r.containedViolations(
			o,
			patterns,
			reported,
			faces,
			fileSet,
			loaded,
			violations,
			snapshot,
		)
	}

	if len(violations) == 0 {
		return nil
	}

	if anyExported(violations) {
		r.targetedFix(o, patterns, reported, faces, violations, snapshot)

		return nil
	}

	r.applyNaming(fileSet, loaded, violations, o, nil)

	return nil
}
