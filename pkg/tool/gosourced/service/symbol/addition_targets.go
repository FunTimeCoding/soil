package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_locator"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func additionTargets(
	snapshot *index.Snapshot,
	all []*packages.Package,
	set *token.FileSet,
	additions []*addition.Parameter,
	names map[string][]string,
	explicit map[string]string,
	index map[string]*types.Package,
	r *output.Results,
) []*addition.Target {
	var result []*addition.Target
	seen := map[string]bool{}
	refuse := func(
		format string,
		arguments ...any,
	) {
		r.AddConcern(
			concern.NewFile(
				constant.ConcernValidation,
				fmt.Sprintf(format, arguments...),
				"",
				false,
			),
		)
	}

	for _, a := range additions {
		o, _, e := symbol_locator.FindDeclaration(
			all,
			a.PackagePath,
			a.Name,
			a.Receiver,
		)

		if e != nil {
			refuse("%s", e)

			continue
		}

		f, okay := o.(*types.Func)

		if !okay {
			refuse("%s in %s is not a function", a.Name, a.PackagePath)

			continue
		}

		if seen[f.FullName()] {
			refuse("%s is listed twice", f.FullName())

			continue
		}

		if !token.IsIdentifier(a.Parameter) || a.Parameter == "_" {
			refuse("%s is not a parameter name", a.Parameter)

			continue
		}

		members := []*types.Func{f}
		family := isInterfaceMethod(f)

		if family {
			var refusals []string
			members, refusals = familyMembers(snapshot, all, set, f, r)

			for _, refusal := range refusals {
				refuse("%s", refusal)
			}

			if len(refusals) > 0 {
				continue
			}
		}

		var declared []*addition.Target
		var elsewhere []*types.Func

		for _, m := range members {
			if seen[m.FullName()] {
				continue
			}

			seen[m.FullName()] = true

			if _, file := symbol_locator.FindOwningFile(all, m.Pos()); file == nil && family {
				elsewhere = append(elsewhere, m)

				continue
			}

			t := additionTarget(all, set, a, m, names, explicit, index, refuse)

			if t != nil {
				t.Family = family
				declared = append(declared, t)
			}
		}

		result = append(result, declared...)

		if len(elsewhere) > 0 && len(declared) > 0 {
			for _, m := range elsewhere {
				result = append(result, callTarget(a, m, declared[0].Type))
			}
		}
	}

	return result
}
