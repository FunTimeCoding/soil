package module_callers

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/caller_count"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
	"maps"
	"slices"
	"strings"
)

func Merge(
	packagePath string,
	typeName string,
	modules []*Callers,
) *result.Callers {
	r := result.NewCallers(packagePath, typeName)
	declaring := slices.IndexFunc(
		modules,
		func(c *Callers) bool { return c.Declares },
	)
	r.Embeds = named_type.Embeds(modules[max(declaring, 0)].Subject)
	declared := map[string]bool{}
	called := map[string][]*result.ModuleCaller{}

	for i, c := range modules {
		if declaring < 0 || i == declaring {
			for _, name := range c.Declared() {
				declared[name] = true
			}
		}

		for name, count := range c.Counts {
			for _, k := range caller_count.Results(count) {
				called[name] = append(
					called[name],
					result.NewModuleCaller(c.Module, k),
				)
			}
		}

		for _, u := range c.Unloaded {
			r.Unloaded = append(
				r.Unloaded,
				result.NewModuleUnloaded(c.Module, u),
			)
		}
	}

	for name := range called {
		if !declared[name] {
			declared[name] = false
		}
	}

	for _, name := range slices.SortedFunc(
		maps.Keys(declared),
		func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		},
	) {
		if len(called[name]) == 0 {
			r.Uncalled = append(r.Uncalled, name)

			continue
		}

		m := result.NewCalledMethod(name, called[name])
		m.Undeclared = declaring >= 0 && !declared[name]
		r.Methods = append(r.Methods, m)
	}

	return r
}
