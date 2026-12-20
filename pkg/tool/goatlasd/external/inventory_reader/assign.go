package inventory_reader

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func assign(
	i *host_index.Index,
	addresses []*client.Address,
) {
	for _, a := range addresses {
		if a == nil {
			continue
		}

		holder := a.Device

		if holder == nil {
			holder = a.VirtualMachine
		}

		if holder == nil {
			continue
		}

		i.Assign(a.Address, *holder)
	}
}
