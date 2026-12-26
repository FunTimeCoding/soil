package server

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (s *Server) resolve(
	explicit *string,
	part string,
	has func(*observability_instance.Instance) bool,
) (string, error) {
	var names []string

	for k := range s.inventory.Instances {
		if i := &s.inventory.Instances[k]; has(i) {
			names = append(names, i.Name)
		}
	}

	if instanceName(explicit) == "" && len(names) == 0 {
		return "", not_found.Format("no instance has a %s", part)
	}

	return inventory.Resolve(instanceName(explicit), names)
}
