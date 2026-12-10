package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/rule"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Rules(
	x context.Context,
	phrase string,
) ([]*rule.Rule, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*rule.Rule, error) {
			return s.client.Rules(y, phrase)
		},
	)
}
