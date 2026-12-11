package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) Navigate(
	x context.Context,
	v *selector.Selector,
	l string,
) error {
	if l == "" {
		return validation.New("url is required")
	}

	t, e := s.resolveTab(x, v)

	if e != nil {
		return e
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.chromium.Page(t.Identifier).Navigate(y, l)
		},
	)
}
