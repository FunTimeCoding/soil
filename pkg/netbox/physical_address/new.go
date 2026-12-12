package physical_address

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/types/virtual_interface"
	"github.com/funtimecoding/soil/pkg/network"
	"github.com/funtimecoding/soil/pkg/notation"
)

func New(a *netbox.MACAddress) *Address {
	var objectType string

	if a.AssignedObjectType.IsSet() {
		objectType = a.GetAssignedObjectType()

		if objectType != "" {
			validateObjectType(objectType)
		} else {
			errors.Warning(
				"empty object type for physical address %s\n",
				a.Display,
			)
		}
	} else {
		objectType = ""
	}

	var object int64

	if a.AssignedObjectId.IsSet() {
		object = a.GetAssignedObjectId()
	}

	var d *netbox.BriefInterface
	var v *virtual_interface.Interface

	if r := a.AssignedObjectType.Get(); r != nil {
		switch *r {
		case constant.InterfaceAddress:
			notation.MustDecode(
				notation.Encode(a.AssignedObject, false),
				&d,
				false,
			)
		case constant.VirtualInterfaceAddress:
			notation.MustDecode(
				notation.Encode(a.AssignedObject, false),
				&v,
				false,
			)
		}
	}

	return &Address{
		Identifier:       a.GetId(),
		Name:             a.GetDisplay(),
		Address:          network.PhysicalAddress(a.GetDisplay()),
		ObjectType:       objectType,
		ObjectIdentifier: object,
		Interface:        d,
		VirtualInterface: v,
		Raw:              a,
	}
}
