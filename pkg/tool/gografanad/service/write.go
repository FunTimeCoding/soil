package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func (s *Service) write(
	x context.Context,
	sources map[string]*request.Datasource,
) []error {
	var result []error
	named := map[string]bool{}

	for _, d := range s.dashboards {
		named[d.Identifier] = true

		if e := s.save(x, d, sources); e != nil {
			result = append(result, e)
		}
	}

	return append(result, s.deleteUnnamed(x, named)...)
}
