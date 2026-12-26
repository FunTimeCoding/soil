package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *postgres_instance.Inventory {
	var result []postgres_instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		result = append(
			result,
			postgres_instance.Instance{
				Name:     name,
				Host:     join.Empty(name, ".example"),
				Database: name,
			},
		)
	}

	return inventory.New[postgres_instance.Instance](result...)
}
