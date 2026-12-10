package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SetChoiceSetChoices(
	x context.Context,
	name string,
	choices []string,
) (*choice_set.Set, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*choice_set.Set, error) {
			return s.client.SetChoiceSetChoices(y, name, choices)
		},
	)
}
