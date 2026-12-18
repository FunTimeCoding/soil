package service

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"

func (s *Service) forgetIfUnwatched(root string) error {
	remaining, e := s.store.Subscriptions(subscription_query.New().Root(root))

	if e != nil {
		return e
	}

	if len(remaining) == 0 {
		s.watcher.Forget(root)
	}

	return nil
}
