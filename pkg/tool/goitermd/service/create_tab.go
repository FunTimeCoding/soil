package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/iterm/session"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTab(x context.Context) (*session.Session, error) {
	return peer.Guarded(context.WithoutCancel(x), s.guard, s.client.CreateTab)
}
