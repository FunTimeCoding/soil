package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func (o *Tester) Inventory() *sqlite_instance.Inventory {
	var result []sqlite_instance.Instance

	for _, n := range o.names {
		result = append(result, *sqlite_instance.New(n, o.Path(n)))
	}

	return inventory.New[sqlite_instance.Instance](result...)
}
