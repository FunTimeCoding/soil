package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"time"
)

func (s *Service) Interval() time.Duration {
	if s.concernTracker.Loaded() {
		return constant.RemediationInterval
	}

	return constant.RemediationRetryInterval
}
