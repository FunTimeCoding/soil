package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium/tab"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tabs(x context.Context) ([]*tab.Tab, error) {
	return peer.Guarded(x, s.guard, s.chromium.Tabs)
}
