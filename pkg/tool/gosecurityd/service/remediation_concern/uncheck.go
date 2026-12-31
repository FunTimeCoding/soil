package remediation_concern

import serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"

func (s *Service) uncheck(reason string) {
	for _, kind := range s.concernTracker.Kinds() {
		s.concernTracker.Uncheck(
			kind,
			serviceConcernConstant.EmptySource,
			reason,
		)
	}
}
