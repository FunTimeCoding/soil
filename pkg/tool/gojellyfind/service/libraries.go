package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/library"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Libraries(x context.Context) ([]*library.Library, error) {
	return peer.Guarded(x, s.guard, s.client.Libraries)
}
