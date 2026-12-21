package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (s *Service) Tabs(x context.Context) ([]*tab.Tab, error) {
	return s.client.Tabs(x)
}
