package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func (s *Service) sources(x context.Context) (map[string]*request.Datasource, error) {
	all, e := peer.Guarded(x, s.guard, s.client.Datasources)

	if e != nil {
		return nil, e
	}

	candidates := map[string][]*datasource.Datasource{}

	for _, d := range all {
		candidates[d.Type] = append(candidates[d.Type], d)
	}

	result := map[string]*request.Datasource{}

	for _, kind := range constant.SourceTypes {
		if named := s.settings.Datasources[kind]; named != "" {
			result[kind] = request.NewDatasource(kind, named)

			continue
		}

		if len(candidates[kind]) == 0 {
			continue
		}

		chosen := pick(candidates[kind])

		if chosen == nil {
			return nil, ambiguous.Format(
				"several %s datasources and none default: name one in the inventory",
				kind,
			)
		}

		result[kind] = request.NewDatasource(chosen.Type, chosen.Identifier)
	}

	return result, nil
}
