package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/issue_count"
)

func (s *Store) IssueCounts(x context.Context) ([]*issue_count.Count, error) {
	var result []*issue_count.Count
	e := s.mapper.WithContext(x).
		Model(error_issue.Stub()).
		Select([]string{constant.ServiceColumn, "COUNT(*) AS count"}).
		Group(constant.ServiceColumn).
		Order(constant.ServiceColumn).
		Scan(&result).
		Error

	return result, e
}
