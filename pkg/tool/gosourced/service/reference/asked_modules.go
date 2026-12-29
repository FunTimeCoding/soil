package reference

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/source/inventory/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
)

func (s *Service) askedModules(name string) ([]module.Module, error) {
	if name == "" {
		return s.inventory.Modules, nil
	}

	for _, m := range s.inventory.Modules {
		if m.Name == name {
			return []module.Module{m}, nil
		}
	}

	return nil, not_found.New(constant.ModuleKind, name)
}
