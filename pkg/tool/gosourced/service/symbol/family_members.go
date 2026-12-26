package symbol

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func familyMembers(
	snapshot *index.Snapshot,
	all []*packages.Package,
	set *token.FileSet,
	m *types.Func,
	r *output.Results,
) ([]*types.Func, []string) {
	members, refusals, leaving := methodFamily(all, m)
	slices.SortFunc(
		members,
		func(
			a *types.Func,
			b *types.Func,
		) int {
			x := set.Position(a.Pos())
			y := set.Position(b.Pos())

			return cmp.Or(
				cmp.Compare(x.Filename, y.Filename),
				cmp.Compare(x.Line, y.Line),
			)
		},
	)

	for _, f := range members {
		position := set.Position(f.Pos())
		r.AddConcern(
			concern.NewLine(
				constant.ConcernFamily,
				types.ObjectString(f, nil),
				position.Filename,
				position.Line,
				"",
				true,
			),
		)
	}

	foreign, dropped := foreignFamily(
		face.New(all, face.WithWorkspace(snapshot)),
		snapshot,
		all,
		members,
	)

	for _, note := range slices.Concat(leaving, dropped) {
		r.AddConcern(
			concern.NewFile(constant.ConcernDroppedSatisfaction, note, "", true),
		)
	}

	return members, slices.Concat(
		refusals,
		foreign,
		familyGenerated(all, set, members),
	)
}
