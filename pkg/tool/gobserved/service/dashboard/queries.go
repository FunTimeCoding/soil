package dashboard

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel_query"
)

func (s *Service) Queries(
	x context.Context,
	identifier string,
) ([]*panel_query.PanelQuery, error) {
	d, e := s.live(x, identifier)

	if e != nil {
		return nil, e
	}

	var model request.Dashboard

	if f := notation.DecodeBytes(notation.Marshal(d.Model), &model); f != nil {
		return nil, fmt.Errorf("read dashboard model %s: %w", identifier, f)
	}

	var result []*panel_query.PanelQuery

	for _, p := range model.Panels {
		for _, t := range p.Targets {
			result = append(
				result,
				panel_query.New(p.Title, p.Type, t.Expression),
			)
		}
	}

	return result, nil
}
