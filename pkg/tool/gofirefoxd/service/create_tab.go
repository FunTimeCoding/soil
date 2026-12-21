package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/firefox/tab"
)

func (s *Service) CreateTab(x context.Context, l string) (*tab.Tab, error) {
	return s.client.CreateTab(x, l)
}
