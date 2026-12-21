package service

import (
	"context"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) Navigate(
	x context.Context,
	identifier int,
	l string,
) error {
	if l == "" {
		return validation.New(browserConstant.FirefoxLocatorRequired)
	}

	return s.client.Navigate(x, identifier, l)
}
