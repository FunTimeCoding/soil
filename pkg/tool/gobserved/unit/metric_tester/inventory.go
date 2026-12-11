package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/prometheus_connection"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *instance.Inventory {
	var result []instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		i := instance.New(name)
		i.Prometheus = prometheus_connection.New(join.Empty(name, ".example"))
		i.Prometheus.Own = o.own
		i.Prometheus.Favourites = o.favourites
		result = append(result, *i)
	}

	return inventory.New[instance.Instance](result...)
}
