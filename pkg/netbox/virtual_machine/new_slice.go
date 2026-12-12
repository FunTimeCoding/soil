package virtual_machine

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.VirtualMachine) []*Machine {
	var result []*Machine

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
