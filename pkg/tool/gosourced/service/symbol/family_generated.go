package symbol

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
)

func familyGenerated(
	all []*packages.Package,
	set *token.FileSet,
	members []*types.Func,
) []string {
	s := load_source.New(nil, all...)
	var result []string

	for _, f := range members {
		if !s.Generated(set.PositionFor(f.Pos(), false).Filename) {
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
