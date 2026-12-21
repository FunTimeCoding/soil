package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (s *Service) AwaitLoad(
	x context.Context,
	identifier int,
	selector string,
	timeout int,
) (*tab.Tab, error) {
	return s.client.AwaitLoad(x, identifier, selector, timeout)
}
