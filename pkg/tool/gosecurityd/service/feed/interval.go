package feed

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"time"
)

func (s *Service) Interval() time.Duration {
	if s.deferred.Load() {
		return constant.ProbeRetryInterval
	}

	return constant.ProbeInterval
}
