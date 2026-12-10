package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/chat"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Chats(
	x context.Context,
	limit int,
) ([]*chat.Chat, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*chat.Chat, error) {
			return s.client.Chats(y, limit)
		},
	)
}
