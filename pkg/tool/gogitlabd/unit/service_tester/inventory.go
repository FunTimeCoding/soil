package service_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/gitlab_instance"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *gitlab_instance.Inventory {
	var result []gitlab_instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		result = append(
			result,
			gitlab_instance.Instance{
				Name: name,
				Host: join.Empty(name, ".example"),
			},
		)
	}

	return inventory.New[gitlab_instance.Instance](result...)
}
