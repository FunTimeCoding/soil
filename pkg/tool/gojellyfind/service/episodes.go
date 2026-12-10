package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Episodes(
	x context.Context,
	seriesIdentifier string,
) ([]*item.Item, error) {
	if seriesIdentifier == "" {
		return nil, validation.New("series_id is required")
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*item.Item, error) {
			return s.client.Episodes(y, seriesIdentifier)
		},
	)
}
