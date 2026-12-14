package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/prometheus_connection"
	"maps"
	"slices"
)

func (o *Tester) Inventory() *instance.Inventory {
	var result []instance.Instance

	for _, name := range slices.Sorted(maps.Keys(o.instances)) {
		i := instance.New(name)
		i.Alertmanager = connection.New(
			join.Empty("alertmanager.", name, ".example"),
		)
		i.Prometheus = prometheus_connection.New(
			join.Empty("prometheus.", name, ".example"),
		)
		i.Loki = connection.New(join.Empty("loki.", name, ".example"))
		result = append(result, *i)
	}

	return inventory.New[instance.Instance](result...)
}
