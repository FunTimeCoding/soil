package gazetteer

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/place"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func New(
	devices []*client.Device,
	machines []*client.VirtualMachine,
	physical []client.PhysicalAddressOwner,
	addresses []*client.Address,
) *Gazetteer {
	result := &Gazetteer{
		place:    map[string]*place.Place{},
		address:  map[string]*place.Place{},
		hardware: map[string]*place.Place{},
	}

	for _, m := range machines {
		result.add(
			place.New(
				netboxConstant.VirtualMachineAddress,
				m.Identifier,
				m.Name,
			).WithStatus(m.Status),
			m.PrimaryAddress,
		)
	}

	for _, d := range devices {
		result.add(
			place.New(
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
