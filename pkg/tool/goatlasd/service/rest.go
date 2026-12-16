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
	merged, f := s.mergeDependencies(fresh, now)

	if f != nil {
		return append(result, f)
	}

	if g := s.resolveDependencies(x, merged); g != nil {
		return append(result, g)
	}

	for _, d := range merged {
		d.Identifier = 0

		if h := s.store.SaveDependency(d); h != nil {
			return append(result, h)
		}
	}

	if _, h := s.store.SweepDependencies(now.Add(-s.retention)); h != nil {
		return append(result, h)
	}

	kept, h := s.store.Dependencies()

	if h != nil {
		return append(result, h)
	}

	s.metric.SetResting(kept)

	return result
}
