package virtual_interface

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Interface struct {
	Identifier     int64                      `json:"id"`
	Name           string                     `json:"name"`
	VirtualMachine netbox.BriefVirtualMachine `json:"virtual_machine"`
}
