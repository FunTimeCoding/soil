package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/prometheus_connection"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
	"slices"
)

func mark(
	v []*target.Target,
	settings *prometheus_connection.Connection,
) {
	for _, t := range v {
		t.Own = slices.Contains(settings.Own, t.Namespace)
		t.Favourite = slices.Contains(settings.Favourites, t.Job)
	}
}
