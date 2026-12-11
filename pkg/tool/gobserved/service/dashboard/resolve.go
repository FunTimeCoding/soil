package dashboard

import (
	"fmt"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func (s *Service) resolve(
	r *request.Datasource,
	sources []*datasource.Datasource,
) (string, string) {
	if r != nil && r.Variable() {
		return "", fmt.Sprintf("datasource variable %s", r.Reference())
	}

	if r != nil && r.Mixed() {
		return "", "query naming the mixed datasource as its own"
	}

	d := referenced(r, sources)

	if d == nil {
		if r == nil || r.Reference() == "" {
			return "", "no default datasource"
		}

		return "", fmt.Sprintf("datasource %s not in grafana", r.Reference())
	}

	if d.Type != grafanaConstant.PrometheusType {
		return "", ""
	}

	if bound, okay := s.settings.Reads[d.Identifier]; okay {
		return bound, ""
	}

	if s.paired {
		return s.instance, ""
	}

	return "", fmt.Sprintf("datasource %s bound to no instance", d.Identifier)
}
