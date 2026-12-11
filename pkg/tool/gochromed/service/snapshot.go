package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/view"
)

func (s *Service) Snapshot(
	x context.Context,
	v *selector.Selector,
) (*view.View, error) {
	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	return s.observe(x, t.Identifier, s.chromium.Page(t.Identifier))
}
