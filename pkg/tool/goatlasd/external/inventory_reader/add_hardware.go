package inventory_reader

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func addHardware(
	i *host_index.Index,
	physical []client.PhysicalAddressOwner,
) {
	for _, v := range physical {
		if v.ObjectKind == nil || v.ObjectIdentifier == nil ||
			v.ObjectName == nil {
			continue
		}

		i.AddHardware(
			v.Address,
			host.New(*v.ObjectKind, *v.ObjectIdentifier, *v.ObjectName),
		)
	}
}
