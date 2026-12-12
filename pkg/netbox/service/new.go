package service

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func New(v *netbox.Service) *Service {
	result := &Service{
		Identifier:  v.Id,
		Name:        v.Name,
		Ports:       v.Ports,
		ParentType:  v.ParentObjectType,
		Parent:      parentName(v.Parent),
		Description: v.GetDescription(),
		Raw:         v,
	}

	if p := v.Protocol.Get(); p != nil && p.Value != nil {
		result.Protocol = string(*p.Value)
	}

	for _, a := range v.Ipaddresses {
		result.Addresses = append(result.Addresses, plainAddress(a.Address))
	}

	result.DomainNameOverride, _ = v.CustomFields[constant.DomainNameOverrideField].(string)

	return result
}
