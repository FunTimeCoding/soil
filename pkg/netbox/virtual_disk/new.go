package virtual_disk

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.VirtualDisk) *Disk {
	return &Disk{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Size:       v.GetSize(),
		Raw:        v,
	}
}
