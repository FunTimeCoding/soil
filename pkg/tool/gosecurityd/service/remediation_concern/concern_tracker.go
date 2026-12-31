package remediation_concern

import "github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"

func (s *Service) ConcernTracker() *concern_tracker.Tracker {
	return s.concernTracker
}
