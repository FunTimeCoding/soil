package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/session"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Sessions(x context.Context) ([]*session.Session, error) {
	return peer.Guarded(x, s.guard, s.client.Sessions)
}
