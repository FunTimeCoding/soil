package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/source"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"slices"
)

func familyGenerated(
	all []*packages.Package,
	set *token.FileSet,
	members []*types.Func,
) []string {
	var result []string

	for _, f := range members {
		i := slices.IndexFunc(
			all,
			func(p *packages.Package) bool {
				return p.Types == f.Pkg()
			},
		)
		var generated bool

		if i >= 0 {
			generated = lint.IsGeneratedPosition(all[i], f.Pos())
		} else {
			generated = source.IsGeneratedFile(set.Position(f.Pos()).Filename)
		}

		if !generated {
			continue
		}

		result = append(
			result,
			fmt.Sprintf(
				"%s.%s is generated code - change its source instead",
				types.TypeString(receiverNamed(f), nil),
				f.Name(),
			),
		)
	}

	return result
}
