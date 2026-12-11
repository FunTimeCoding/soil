package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) CloseTab(
	x context.Context,
	v *selector.Selector,
) (*tab.Tab, error) {
	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	if f := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.chromium.CloseTab(y, t.Identifier)
		},
	); f != nil {
		return nil, f
	}

	return t, nil
}
