package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/source_nat"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SourceNatRules(
	x context.Context,
	phrase string,
) ([]*source_nat.Rule, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*source_nat.Rule, error) {
			return s.client.SourceNatRules(y, phrase)
		},
	)
}
