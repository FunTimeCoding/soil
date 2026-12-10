package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/store/label"
)

func (s *Service) VirtualLabels(
	x context.Context,
	machine string,
) ([]*label.Label, error) {
	m, e := s.virtualMachineByName(x, machine)

	if e != nil {
		return nil, e
	}

	return s.store.Labels(netboxConstant.VirtualMachineAddress, m.Identifier)
}
