package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
)

func (s *Service) Concerns() *concern_report.Report {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	result := concern_report.New()
	result.Page = s.page
	latest := s.clock().Add(-constant.RemediationConcernAge)

	for _, c := range s.openConcerns {
		if !c.StartTime.After(latest) {
			result.Add(c)
		}
	}

	if s.reason != "" {
		result.Uncheck(constant.OverdueReboot, s.reason)
		result.Uncheck(constant.OverdueUpgrade, s.reason)
	}

	return result
}
