package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *proxmox_instance.Inventory {
	var result []proxmox_instance.Instance

	for index, name := range slices.Sorted(maps.Keys(o.instances)) {
		result = append(
			result,
			proxmox_instance.Instance{
				Name:  name,
				Host:  join.Empty(name, ".example"),
				Index: index,
			},
		)
	}

	return inventory.New[proxmox_instance.Instance](result...)
}
