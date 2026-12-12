package virtual_disk

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.VirtualDisk) []*Disk {
	var result []*Disk

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
