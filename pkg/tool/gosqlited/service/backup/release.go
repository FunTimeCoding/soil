package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (s *Service) release(
	x context.Context,
	instance string,
) (bool, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		return false, e
	}

	mode, f := c.JournalMode(x)

	if f != nil {
		return false, f
	}

	s.pool.Forget(instance, c)

	return mode == constant.JournalModeWal, nil
}
