package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/board/layout/row"
)

func (s *Service) rowValues(
	x context.Context,
	rows []*row.Row,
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
