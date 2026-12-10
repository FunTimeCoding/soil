package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Item(
	x context.Context,
	identifier string,
) (*item.Item, error) {
	if identifier == "" {
		return nil, validation.New("id is required")
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*item.Item, error) {
			return s.client.Item(y, identifier)
		},
	)
}
