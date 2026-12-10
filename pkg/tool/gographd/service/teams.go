package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/team"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Teams(x context.Context) ([]*team.Team, error) {
	return peer.Guarded(x, s.guard, s.client.Teams)
}
