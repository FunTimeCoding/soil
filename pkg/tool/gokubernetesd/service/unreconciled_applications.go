package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
)

func (s *Service) unreconciledApplications(
	x context.Context,
	cluster string,
) ([]*concern.Concern, error) {
	applications, e := s.ArgocdApplications(x, cluster)

	if e != nil {
		return nil, e
	}

	var names []string
	reasons := map[string]string{}

	for _, a := range applications {
		if reason := unreconciledReason(a); reason != "" {
			names = append(names, a.Name)
			reasons[a.Name] = reason
		}
	}

	times, f := s.startTimeStore.Put(
		x,
		constant.UnreconciledApplication,
		cluster,
		names,
		s.clock(),
	)

	if f != nil {
		return nil, f
	}

	result := make([]*concern.Concern, 0, len(names))

	for _, n := range names {
		result = append(
			result,
			concern.New(
				constant.UnreconciledApplication,
				n,
				fmt.Sprintf(constant.ApplicationStateFormat, n, reasons[n]),
				times[n],
				s.applicationLink(n),
			),
		)
	}

	return result, nil
}
