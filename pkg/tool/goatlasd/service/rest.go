package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"time"
)

func (s *Service) Rest(x context.Context) []error {
	var result []error
	fresh, e := peer.Guarded(x, s.dependencyGuard, s.dependency.Dependencies)

	if e != nil {
		result = append(result, e)
	}

	now := time.Now()
	merged, f := s.mergeDependencies(x, fresh, now)

	if f != nil {
		return append(result, f)
	}

	if g := s.resolveDependencies(x, merged); g != nil {
		return append(result, g)
	}

	for _, d := range merged {
		d.Identifier = 0

		if h := s.store.SaveDependency(x, d); h != nil {
			return append(result, h)
		}
	}

	if _, h := s.store.SweepDependencies(x, now.Add(-s.retention)); h != nil {
		return append(result, h)
	}

	return result
}
