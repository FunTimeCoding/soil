package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/content"
)

func (s *Service) ReadTab(
	x context.Context,
	identifier int,
	raw bool,
) (*content.Content, error) {
	return s.client.ReadTab(x, identifier, raw)
}
