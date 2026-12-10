package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ChoiceSetByName(
	x context.Context,
	n string,
) (*choice_set.Set, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*choice_set.Set, error) {
			return s.client.ChoiceSet(y, n)
		},
	)
}
