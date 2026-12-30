package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"time"
)

func (s *Service) Interval() time.Duration {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if s.unread {
		return constant.RemediationRetryInterval
	}

	return constant.RemediationInterval
}
