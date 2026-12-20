package inventory_reader

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func addMachines(
	i *host_index.Index,
	machines []*client.VirtualMachine,
) {
	for _, m := range machines {
		i.Add(
			host.New(
				netboxConstant.VirtualMachineAddress,
				m.Identifier,
				m.Name,
			).WithStatus(m.Status),
			text(m.PrimaryAddress),
		)
	}
}
