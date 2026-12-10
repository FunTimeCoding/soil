package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
)

func (s *Service) RemoveVirtualLabel(
	x context.Context,
	machine string,
	key string,
) error {
	m, e := s.virtualMachineByName(x, machine)

	if e != nil {
		return e
	}

	return s.store.RemoveLabel(
		netboxConstant.VirtualMachineAddress,
		m.Identifier,
		key,
	)
}
