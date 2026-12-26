package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/prometheus_connection"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *observability_instance.Inventory {
	var result []observability_instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		i := observability_instance.New(name)
		i.Prometheus = prometheus_connection.New(join.Empty(name, ".example"))
		i.Prometheus.Own = o.own
		i.Prometheus.Favourites = o.favourites
		result = append(result, *i)
	}

	return inventory.New[observability_instance.Instance](result...)
}
