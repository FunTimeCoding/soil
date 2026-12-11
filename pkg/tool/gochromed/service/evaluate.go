package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
)

func (s *Service) Evaluate(
	x context.Context,
	v *selector.Selector,
	expression string,
) (any, error) {
	if expression == "" {
		return nil, validation.New("expression is required")
	}

	t, e := s.resolveTab(x, v)

	if e != nil {
		return nil, e
	}

	var result any

	if f := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.chromium.Page(t.Identifier).EvaluatePromise(
				y,
				expression,
				&result,
			)
		},
	); f != nil {
		return nil, f
	}

	return result, nil
}
