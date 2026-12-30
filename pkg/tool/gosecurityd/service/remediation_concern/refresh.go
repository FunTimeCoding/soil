package remediation_concern

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"slices"
)

func (s *Service) Refresh(x context.Context) []error {
	details, e := s.system.Details(x)

	if e != nil {
		return s.fail(e)
	}

	if slices.ContainsFunc(details, unchecked) {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		s.reason = constant.RemediationTrackerUnread

		return nil
	}

	items, f := s.openItems(x)

	if f != nil {
		return s.fail(f)
	}

	times, g := s.store.PutOpenRemediations(x, subjects(items), s.clock())

	if g != nil {
		return s.fail(g)
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.openConcerns = s.itemConcerns(items, times, staleHosts(details))
	s.reason = ""
	s.unread = false

	return nil
}
