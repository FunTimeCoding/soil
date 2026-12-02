package query

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (s *Service) Explain(
	x context.Context,
	instance string,
	sql string,
) (*result.Result, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		return nil, e
	}

	v, f := c.Query(x, join.Space(constant.ExplainPrefix, sql))

	if f != nil {
		return nil, theirs(x, f)
	}

	return v, nil
}
