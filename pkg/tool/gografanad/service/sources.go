package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) sources(x context.Context) (map[string]*request.Datasource, error) {
	all, e := peer.Guarded(x, s.guard, s.client.Datasources)

	if e != nil {
		return nil, e
	}

	byType := map[string][]*datasource.Datasource{}

	for _, d := range all {
		byType[d.Type] = append(byType[d.Type], d)
	}

	result := map[string]*request.Datasource{}

	for kind, candidates := range byType {
		chosen := pick(candidates)

		if chosen == nil {
			return nil, ambiguous.Format(
				"several %s datasources and none default",
				kind,
			)
		}

		result[kind] = request.NewDatasource(chosen.Type, chosen.Identifier)
	}

	return result, nil
}
