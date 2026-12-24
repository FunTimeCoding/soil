package whitelist

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/profile_domain"
	"slices"
)

func (s *Service) Watch(x context.Context) []error {
	domains, e := s.ProfileDomains(x)
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e != nil {
		if s.failing {
			return nil
		}

		s.failing = true

		return []error{e}
	}

	s.failing = false

	if slices.EqualFunc(
		s.seen,
		domains,
		func(a *profile_domain.Domain, b *profile_domain.Domain) bool {
			return *a == *b
		},
	) {
		return nil
	}
	s.seen = domains
	s.notifier.NotifyDebounced()

	return nil
}
