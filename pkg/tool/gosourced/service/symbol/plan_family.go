package symbol

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol/rename_plan"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol_rename"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func planFamily(
	snapshot *index.Snapshot,
	all []*packages.Package,
	set *token.FileSet,
	m *types.Func,
	n *symbol_rename.Rename,
	r *output.Results,
) []*rename_plan.Plan {
	members, refusals := familyMembers(snapshot, all, set, m, r)
	refusals = append(refusals, familyCollisions(all, members, n.NewName)...)

	for _, refusal := range refusals {
		r.AddConcern(
			concern.NewFile(constant.ConcernValidation, refusal, "", false),
		)
	}

	if len(refusals) > 0 {
		return nil
	}

	result := make([]*rename_plan.Plan, 0, len(members))

	for _, f := range members {
		result = append(
			result,
			rename_plan.New(
				symbol_rename.New(
					n.OldName,
					n.NewName,
					receiverNamed(f).Obj().Name(),
				),
				f,
				resolve.FindAllReferences(all, f),
			),
		)
	}

	return result
}
