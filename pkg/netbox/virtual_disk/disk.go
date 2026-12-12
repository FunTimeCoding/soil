package virtual_disk

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Disk struct {
	Identifier int64
	Name       string
	Size       int32
	Raw        *netbox.VirtualDisk
}
