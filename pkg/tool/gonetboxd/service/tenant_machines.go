package service

import (
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"slices"
)

func tenantMachines(
	v []*virtual_machine.Machine,
	tenants []string,
) []*virtual_machine.Machine {
	var result []*virtual_machine.Machine

	for _, m := range v {
		if slices.Contains(tenants, m.Tenant) {
			result = append(result, m)
		}
	}

	return result
}
