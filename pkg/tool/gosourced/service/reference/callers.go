package reference

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/caller_count"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func (s *Service) Callers(
	directory string,
	packagePath string,
	typeName string,
) (*result.Callers, error) {
	v := s.workspace.Refresh()
	loaded, broken, _, e := v.LenientDependentPackages(directory, packagePath)

	if e != nil {
		return nil, e
	}

	subject, f := findType(loaded, broken, packagePath, typeName)

	if f != nil {
		return nil, f
	}

	own := v.Snapshot(directory).Covers(packagePath)
	counts := caller_count.Count(loaded, subject, mainModule(loaded))
	r := result.NewCallers(packagePath, typeName)
	r.Embeds = named_type.Embeds(subject)
	r.Unloaded = unloadedPackages(broken)

	for _, m := range named_type.Methods(subject) {
		callers := counts[m.Name()]

		if len(callers) > 0 {
			r.Methods = append(
				r.Methods,
				result.NewCalledMethod(m.Name(), caller_count.Results(callers)),
			)

			continue
		}

		if own || m.Exported() {
			r.Uncalled = append(r.Uncalled, m.Name())
		}
	}

	return r, nil
}
