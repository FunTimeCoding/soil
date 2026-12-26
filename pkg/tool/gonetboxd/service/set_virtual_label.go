package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) SetVirtualLabel(
	x context.Context,
	machine string,
	key string,
	value string,
) (*label.Label, error) {
	m, e := s.netboxVirtualMachine(x, machine)

	if e != nil {
		return nil, e
	}

	return s.store.SetLabel(
		x,
		netboxConstant.VirtualMachineAddress,
		m.Identifier,
		key,
		value,
	)
}
