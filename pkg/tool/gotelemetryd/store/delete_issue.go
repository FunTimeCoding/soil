package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
)

func (s *Store) DeleteIssue(
	x context.Context,
	identifier uint,
) error {
	r := s.mapper.WithContext(x).
		Where("id = ?", identifier).
		Delete(error_issue.Stub())

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return not_found.New(constant.IssueKind, identifier)
	}

	return nil
}
