package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/score"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Score(
	x context.Context,
	taskIdentifier string,
	direction string,
) (*score.Score, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*score.Score, error) {
			return s.client.Score(y, taskIdentifier, direction)
		},
	)
}
