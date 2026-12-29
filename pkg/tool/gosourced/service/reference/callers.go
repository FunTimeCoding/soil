package reference

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/reference/module_callers"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
)

func (s *Service) Callers(
	moduleName string,
	packagePath string,
	typeName string,
) (*result.Callers, error) {
	asked, e := s.askedModules(moduleName)

	if e != nil {
		return nil, e
	}

	v := s.workspace.Refresh()
	var refusal error = validation.New("unknown package: %s", packagePath)
	var modules []*module_callers.Callers
	homeRefused := false

	for _, m := range asked {
		_, declares := v.Snapshot(m.Directory).Graph().Units[packagePath]
		c, f := readCallers(v, m, declares, packagePath, typeName)

		if validation.Is(f) {
			if !homeRefused {
				refusal = f
				homeRefused = declares
			}

			continue
		}

		if f != nil {
			return nil, f
		}

		if c != nil {
			modules = append(modules, c)
		}
	}

	if len(modules) == 0 {
		return nil, refusal
	}

	return module_callers.Merge(packagePath, typeName, modules), nil
}
