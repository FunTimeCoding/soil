package reading

import "github.com/funtimecoding/soil/pkg/grafana/request"

func Source(
	p *request.Panel,
	t *request.Target,
) *request.Datasource {
	if p.Datasource == nil || p.Datasource.Mixed() {
		return t.Datasource
	}

	return p.Datasource
}
