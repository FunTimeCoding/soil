package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CustomFields(x context.Context) ([]*custom_field.Field, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*custom_field.Field, error) {
			return s.client.CustomFields(y)
		},
	)
}
