package remediation_concern

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"slices"
)

func (s *Service) Refresh(x context.Context) []error {
	details, e := s.system.Details(x)

	if e != nil {
		s.uncheck(e.Error())

		return []error{e}
	}

	if slices.ContainsFunc(details, unchecked) {
		s.uncheck(constant.RemediationTrackerUnread)

		return nil
	}

	if f := s.putConcerns(x, staleHosts(details)); f != nil {
		s.uncheck(f.Error())

		return []error{f}
	}

	return nil
}
