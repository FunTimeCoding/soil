package network

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/network"
	networkConstant "github.com/funtimecoding/soil/pkg/network/constant"
	"net"
)

func New(i *netbox.Interface) *Interface {
	var name string

	if s := i.GetName(); s != "" {
		name = i.GetName()
	} else {
		name = constant.NoName
	}

	var h net.HardwareAddr

	if s := i.GetMacAddress(); s != "" {
		h = network.PhysicalAddress(s)
	} else {
		h = networkConstant.NullPhysicalAddress
	}

	var t netbox.BulkInterfaceRequestType

	if i.Type.Value != nil {
		t = *i.Type.Value
		validateType(t)
	}

	return &Interface{
		Identifier:        i.GetId(),
		Name:              name,
		Description:       i.GetDescription(),
		Type:              t,
		ManagementOnly:    i.GetMgmtOnly(),
		EthernetPowerMode: string(i.PoeMode.GetValue()),
		EthernetPowerType: string(i.PoeType.GetValue()),
		PhysicalAddress:   h,
		Contexts:          i.GetVdcs(),
		VirtualNetworks:   i.GetTaggedVlans(),
		WirelessNetworks:  i.GetWirelessLans(),
		Raw:               i,
	}
}
