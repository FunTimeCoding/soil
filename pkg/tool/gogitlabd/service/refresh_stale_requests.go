package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"slices"
)

func (s *Service) RefreshStaleRequests(x context.Context) []error {
	var failures []error
	before := s.StaleRequests()

	for _, i := range s.inventory.Instances {
		requests, e := s.openRequests(x, i.Name)

		if e != nil {
			failures = append(failures, e)
			s.concernTracker.Uncheck(constant.StaleRequest, i.Name, e.Error())

			continue
		}

		s.mutex.Lock()
		s.open[i.Name] = requests
		s.mutex.Unlock()
		s.concernTracker.Put(
			constant.StaleRequest,
			i.Name,
			requestConcerns(requests),
		)
	}

	if !slices.EqualFunc(before, s.StaleRequests(), sameRequest) {
		s.notifier.NotifyDebounced()
	}

	return failures
}
