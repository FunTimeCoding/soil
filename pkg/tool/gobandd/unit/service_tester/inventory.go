package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *band_instance.Inventory {
	var result []band_instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		result = append(
			result,
			band_instance.Instance{
				Name: name,
				Host: join.Empty(name, ".example"),
			},
		)
	}

	return inventory.New[band_instance.Instance](result...)
}
