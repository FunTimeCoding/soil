package transcript

import "github.com/funtimecoding/soil/pkg/tool/goclauded/domain/tool_coverage"

func (s *Service) Coverage() []*tool_coverage.Server {
	s.reports.RLock()
	held := s.heldCoverage
	s.reports.RUnlock()

	if held != nil {
		return held
	}

	result := s.computeCoverage()
	s.reports.Lock()
	s.heldCoverage = result
	s.reports.Unlock()

	return result
}
