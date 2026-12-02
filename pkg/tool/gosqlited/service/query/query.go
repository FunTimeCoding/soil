package query

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/execution"
)

func (s *Service) Query(
	x context.Context,
	instance string,
	sql string,
) (*execution.Execution, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		return nil, e
	}

	v, f := c.Execute(x, sql, constant.RowLimit)

	if f != nil {
		return nil, theirs(x, f)
	}

	return v, nil
}
