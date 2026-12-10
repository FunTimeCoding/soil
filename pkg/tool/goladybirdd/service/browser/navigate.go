package browser

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) Navigate(
	x context.Context,
	tab string,
	locator string,
) error {
	if locator == "" {
		return validation.New("url is required")
	}

	t, e := s.resolveTab(x, tab)

	if e != nil {
		return e
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.Navigate(y, t, locator)
		},
	)
}
