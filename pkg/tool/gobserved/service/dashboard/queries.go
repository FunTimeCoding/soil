package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/reading"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel_query"
)

func (s *Service) Queries(
	x context.Context,
	identifier string,
) ([]*panel_query.PanelQuery, error) {
	model, e := s.model(x, identifier)

	if e != nil {
		return nil, e
	}

	var result []*panel_query.PanelQuery

	for _, p := range reading.Panels(model) {
		for _, t := range p.Targets {
			result = append(
				result,
				panel_query.New(p.Title, p.Type, t.Expression),
			)
		}
	}

	return result, nil
}
