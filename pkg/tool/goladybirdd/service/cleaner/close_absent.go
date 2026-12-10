package cleaner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) closeAbsent(x context.Context) error {
	known := s.tabs.Tracked()

	if len(known) == 0 {
		return nil
	}

	tree, e := peer.Guarded(x, s.guard, s.client.Tree)

	if e != nil {
		return e
	}

	s.tabs.CloseAbsent(known, tree)

	return nil
}
