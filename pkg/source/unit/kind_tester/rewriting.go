package kind_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/index/kind"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"go/types"
	"golang.org/x/tools/go/packages"
	"os"
)

func Rewriting(
	name string,
	trigger string,
	path string,
	content string,
) *kind.Kind {
	return kind.New(
		name,
		func() any {
			return new(string)
		},
		func(p *packages.Package) any {
			if p.PkgPath == trigger {
				errors.PanicOnError(os.WriteFile(path, []byte(content), 0644))
			}

			var typed []string

			for _, n := range p.Types.Scope().Names() {
				typed = append(
					typed,
					join.Empty(
						n,
						":",
						types.TypeString(p.Types.Scope().Lookup(n).Type(), nil),
					),
				)
			}

			return new(join.Space(typed...))
		},
		func(p *types.Package) any {
			return new(p.Path())
		},
	)
}
