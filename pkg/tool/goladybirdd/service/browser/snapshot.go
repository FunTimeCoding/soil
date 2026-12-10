package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/view"
)

func (s *Service) Snapshot(
	x context.Context,
	tab string,
) (*view.View, error) {
	t, e := s.resolveTab(x, tab)

	if e != nil {
		return nil, e
	}

	return s.observe(x, t)
}
