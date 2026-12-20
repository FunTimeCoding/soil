package inventory_reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

func Read(
	x context.Context,
	c face.Client,
) (*host_index.Index, error) {
	devices, e := c.ListDevices(x, nil)

	if e != nil {
		return nil, e
	}

	machines, f := c.ListVirtualMachines(x)

	if f != nil {
		return nil, f
	}

	physical, g := c.ListPhysicalAddresses(x)

	if g != nil {
		return nil, g
	}

	addresses, h := c.ListPrefixAddresses(x, constant.EveryAddress)

	if h != nil {
		return nil, h
	}

	result := host_index.New()
	addMachines(result, machines)
	addDevices(result, devices)
	addHardware(result, physical)
	assign(result, addresses)

	return result, nil
}
