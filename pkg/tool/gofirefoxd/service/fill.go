package service

import (
	"context"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/firefox/element"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) Fill(
	x context.Context,
	identifier int,
	selector string,
	value string,
	direct bool,
) (*element.Element, error) {
	if selector == "" {
		return nil, validation.New(browserConstant.FirefoxSelectorRequired)
	}

	return s.client.Fill(x, identifier, selector, value, direct)
}
