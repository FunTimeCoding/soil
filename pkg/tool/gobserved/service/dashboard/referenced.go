package dashboard

import (
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func referenced(
	r *request.Datasource,
	sources []*datasource.Datasource,
) *datasource.Datasource {
	for _, d := range sources {
		if r == nil || r.Reference() == "" {
			if d.Default {
				return d
			}

			continue
		}

		if d.Identifier == r.Reference() || d.Name == r.Reference() {
			return d
		}
	}

	return nil
}
