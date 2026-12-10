package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateSelectionField(
	x context.Context,
	name string,
	label string,
	choiceSet string,
) (*custom_field.Field, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*custom_field.Field, error) {
			return s.client.CreateSelectionField(y, name, label, choiceSet)
		},
	)
}
