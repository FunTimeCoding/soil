package service

import (
	"cmp"
	"fmt"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"maps"
	"slices"
)

func (s *Service) Concerns() *concern_report.Report {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	result := concern_report.New()

	if s.argocdLocator != "" {
		result.Page = join.Empty(s.argocdLocator, constant.ApplicationListPath)
	}

	latest := s.clock().Add(-constant.ApplicationConcernAge)

	for _, concerns := range s.unreconciled {
		for _, c := range concerns {
			if !c.StartTime.After(latest) {
				result.Add(c)
			}
		}
	}

	slices.SortFunc(
		result.Concerns,
		func(a *concern.Concern, b *concern.Concern) int {
			return cmp.Or(
				a.StartTime.Compare(b.StartTime),
				cmp.Compare(a.Subject, b.Subject),
			)
		},
	)
	var reasons []string

	for _, name := range slices.Sorted(maps.Keys(s.uncheckedReason)) {
		reasons = append(
			reasons,
			fmt.Sprintf(
				constant.ApplicationFailFormat,
				name,
				s.uncheckedReason[name],
			),
		)
	}

	if len(reasons) > 0 {
		result.Uncheck(
			constant.UnreconciledApplication,
			join.CommaSpace(reasons),
		)
	}

	return result
}
