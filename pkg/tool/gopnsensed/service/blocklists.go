package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/blocklist"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Blocklists(
	x context.Context,
	phrase string,
) ([]*blocklist.Blocklist, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*blocklist.Blocklist, error) {
			return s.client.Blocklists(y, phrase)
		},
	)
}
