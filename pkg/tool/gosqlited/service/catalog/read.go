package catalog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
)

func (s *Service) read(
	x context.Context,
	instance string,
	sql string,
	a ...any,
) (*result.Result, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		return nil, e
	}

	v, f := c.Query(x, sql, a...)

	if f != nil {
		return nil, ours(x, f)
	}

	return v, nil
}
