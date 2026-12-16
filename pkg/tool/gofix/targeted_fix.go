package gofix

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/index/xref"
	"github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"slices"
)

func (r *run) targetedFix(
	o *option.Fix,
	patterns []string,
	reported map[string]bool,
	faces *face.Set,
	violations []Violation,
	snapshot *index.Snapshot,
) {
	i := snapshot.References()

	if len(i.Unindexed()) > 0 {
		r.fixModule(o, patterns, reported, faces)

		return
	}

	extended := slices.Clone(patterns)

	for _, v := range violations {
		t, okay := xref.Target(v.object)

		if !okay {
			r.fixModule(o, patterns, reported, faces)

			return
		}

		for _, unit := range i.Referencing(t) {
			extended = append(extended, i.Directory(unit))
		}
	}

	extended = slices.Compact(slices.Sorted(slices.Values(extended)))

	if 2*len(extended) > i.Count() {
		r.fixModule(o, patterns, reported, faces)

		return
	}

	all, fileSet := r.remembered(o.Root, extended)
	again := FindViolations(all, reported, faces)

	if len(again) > 0 {
		r.applyNaming(fileSet, all, again, o, snapshot.UnitFiles())
	}
}
