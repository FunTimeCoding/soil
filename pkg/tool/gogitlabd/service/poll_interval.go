package service

import (
	"github.com/funtimecoding/soil/pkg/gitlab/status"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"time"
)

func (s *Service) PollInterval() time.Duration {
	for _, e := range s.Entries() {
		if status.Active(e.Status) {
			return constant.ActivePollInterval
		}
	}

	return constant.PollInterval
}
