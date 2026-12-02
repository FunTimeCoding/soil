package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
)

func (o *Tester) Inventory() *instance.Inventory {
	var result []instance.Instance

	for _, n := range o.names {
		result = append(result, *instance.New(n, o.Path(n)))
	}

	return inventory.New[instance.Instance](result...)
}
