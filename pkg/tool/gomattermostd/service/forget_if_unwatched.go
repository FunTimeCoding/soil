package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
)

func (s *Service) forgetIfUnwatched(x context.Context, root string) error {
	remaining, e := s.store.Subscriptions(
		x,
		subscription_query.New().Root(root),
	)

	if e != nil {
		return e
	}

	if len(remaining) == 0 {
		s.watcher.Forget(root)
	}

	return nil
}
