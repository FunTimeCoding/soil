package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
)

func (s *Store) Issue(
	x context.Context,
	identifier uint,
) (*error_issue.Issue, error) {
	result := error_issue.Stub()

	if e := relational.FetchOne(
		s.mapper.WithContext(x).Where("id = ?", identifier),
		result,
		constant.IssueKind,
		identifier,
	); e != nil {
		return nil, e
	}

	return result, nil
}
