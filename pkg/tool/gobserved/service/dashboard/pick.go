package dashboard

import "github.com/funtimecoding/soil/pkg/grafana/datasource"

func pick(candidates []*datasource.Datasource) *datasource.Datasource {
	if len(candidates) == 1 {
		return candidates[0]
	}

	for _, c := range candidates {
		if c.Default {
			return c
		}
	}

	return nil
}
