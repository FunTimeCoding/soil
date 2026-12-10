package dashboard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func (s *Service) write(
	x context.Context,
	sources map[string]*request.Datasource,
) []error {
	folder, e := s.folder(x)

	if e != nil {
		return []error{e}
	}

	var result []error
	named := map[string]bool{}

	for _, d := range s.dashboards {
		named[d.Identifier] = true

		if f := s.save(x, d, sources, folder); f != nil {
			result = append(result, f)
		}
	}

	return append(result, s.deleteUnnamed(x, named)...)
}
