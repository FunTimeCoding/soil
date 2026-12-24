package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"golang.org/x/tools/go/callgraph/rta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

func reached(loaded []*packages.Package) map[string]bool {
	program, all := ssautil.AllPackages(loaded, ssa.InstantiateGenerics)
	program.Build()
	var roots []*ssa.Function

	for _, m := range ssautil.MainPackages(all) {
		for _, name := range []string{constant.InitFunction, constant.MainFunction} {
			if f := m.Func(name); f != nil {
				roots = append(roots, f)
			}
		}
	}

	r := rta.Analyze(roots, false)
	result := map[string]bool{}

	for f := range ssautil.AllFunctions(program) {
		origin := f

		if f.Origin() != nil {
			origin = f.Origin()
		}

		if origin.Object() == nil || origin.Synthetic != "" {
			continue
		}

		k := program.Fset.Position(origin.Pos()).String()
		_, live := r.Reachable[f]
		result[k] = result[k] || live
	}

	return result
}
