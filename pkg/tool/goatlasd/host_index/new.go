package host_index

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func New(
	devices []*client.Device,
	machines []*client.VirtualMachine,
	physical []client.PhysicalAddressOwner,
	addresses []*client.Address,
) *Index {
	result := &Index{
		name:     map[string]*host.Host{},
		address:  map[string]*host.Host{},
		hardware: map[string]*host.Host{},
	}

	for _, m := range machines {
		result.add(
			host.New(
				netboxConstant.VirtualMachineAddress,
				m.Identifier,
				m.Name,
			).WithStatus(m.Status),
			m.PrimaryAddress,
		)
	}

	for _, d := range devices {
		result.add(
			host.New(
				netboxConstant.DeviceAddress,
				d.Identifier,
				d.Name,
			).WithStatus(d.Status),
			d.PrimaryAddress,
		)
	}

	for _, p := range physical {
		result.addHardware(&p)
	}

	for _, a := range addresses {
		result.addAssigned(a)
	}

	return result
}
