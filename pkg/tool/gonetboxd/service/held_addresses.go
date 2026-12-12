package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (s *Service) heldAddresses(
	x context.Context,
	parentType string,
	parent string,
) ([]*internet_address.Address, error) {
	if parentType == netboxConstant.VirtualMachineObject {
		return s.client.VirtualMachineAddresses(x, parent)
	}

	return s.client.DeviceAddresses(x, parent)
}
