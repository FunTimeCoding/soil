package convert

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func Service(s *service.Service) *server.Service {
	result := &server.Service{
		Identifier:         s.Identifier,
		Name:               s.Name,
		Protocol:           s.Protocol,
		Ports:              s.Ports,
		Description:        filled(s.Description),
		DomainNameOverride: filled(s.DomainNameOverride),
	}

	if result.Ports == nil {
		result.Ports = []int32{}
	}

	if s.ParentType == netboxConstant.VirtualMachineObject {
		result.VirtualMachine = filled(s.Parent)
	} else {
		result.Device = filled(s.Parent)
	}

	if len(s.Addresses) > 0 {
		result.Addresses = &s.Addresses
	}

	return result
}
