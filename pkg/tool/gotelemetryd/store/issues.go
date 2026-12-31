package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
)

func (s *Store) Issues(x context.Context) ([]*error_issue.Issue, error) {
	var result []*error_issue.Issue
	e := s.mapper.WithContext(x).
		Omit(constant.ReportColumn).
		Order("last_time DESC, id DESC").
		Find(&result).
		Error

	return result, e
}
