package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) VirtualMachine(
	x context.Context,
	name string,
) (
	*virtual_machine.Machine,
	[]*label.Label,
	error,
) {
	m, e := s.netboxVirtualMachine(x, name)

	if e != nil {
		return nil, nil, e
	}

	labels, e := s.store.Labels(
		x,
		netboxConstant.VirtualMachineAddress,
		m.Identifier,
	)

	if e != nil {
		return nil, nil, e
	}

	return m, labels, nil
}
