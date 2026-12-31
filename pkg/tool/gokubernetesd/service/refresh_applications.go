package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"maps"
	"slices"
)

func (s *Service) RefreshApplications(x context.Context) []error {
	var failures []error

	for _, name := range slices.Sorted(maps.Keys(s.clusters)) {
		concerns, e := s.unreconciledApplications(x, name)

		if e != nil && !not_configured.Is(e) {
			failures = append(failures, e)
			s.concernTracker.Uncheck(
				constant.UnreconciledApplication,
				name,
				e.Error(),
			)

			continue
		}

		s.concernTracker.Put(constant.UnreconciledApplication, name, concerns)
	}

	return failures
}
