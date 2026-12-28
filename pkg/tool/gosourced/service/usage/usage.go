package usage

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/caller_count"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
	"slices"
	"strings"
)

func (s *Service) Usage(
	directory string,
	packagePath string,
	typeName string,
) (*result.Usage, error) {
	v := s.workspace.Refresh()
	loaded, broken, _, e := v.LenientDependentPackages(directory, packagePath)

	if e != nil {
		return nil, e
	}

	home := homePackage(loaded, packagePath)

	if home == nil {
		for _, p := range broken {
			if p.PkgPath == packagePath {
				return nil, resolve.LoadFailure(p, p.Errors[0])
			}
		}

		return nil, validation.New("unknown package: %s", packagePath)
	}

	missing := unloaded{}
	noteUnloaded(missing, broken, constant.UsageLostCallers)
	subject := subjectType(home, typeName)

	if subject == nil {
		return nil, validation.New(
			"no struct type %s in %s",
			typeName,
			packagePath,
		)
	}

	module := home.Module.Path
	methods, functions := declarations(home, subject, module)
	keys := map[string]bool{}

	for _, r := range methods {
		walkFunctions(r, functions)

		for k := range r.Keys {
			keys[k] = true
		}
	}

	stores, f := storeReadings(v, directory, module, keys, missing)

	if f != nil {
		return nil, f
	}

	tables, g := tableNames(v, directory, stores, missing)

	if g != nil {
		return nil, g
	}

	counts := caller_count.Count(loaded, subject, module)
	names := make([]string, 0, len(methods))

	for n, r := range methods {
		r.Callers = counts[n]
		names = append(names, n)
	}

	slices.SortFunc(
		names,
		func(a, b string) int {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		},
	)
	var entries []*result.UsageMethod

	for _, n := range names {
		entries = append(entries, methodResult(methods, n, stores, tables))
	}

	return result.NewUsage(
		packagePath,
		typeName,
		structFields(subject),
		entries,
		unloadedResults(missing),
	), nil
}
