package link_board

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition/board_layout/query_row"
)

func (s *Service) rowValues(
	x context.Context,
	rows []*query_row.Row,
) ([]string, []error) {
	var result []string
	var failed []error

	for _, v := range rows {
		value, e := s.queryValue(x, v.Query)
		result = append(result, value)

		if e != nil {
			failed = append(failed, e)
		}
	}

	return result, failed
}
