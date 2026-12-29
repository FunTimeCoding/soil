package service

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
)

func (s *Service) unreadReason() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	var result []string

	for _, i := range s.inventory.Instances {
		reason, failed := s.openFailure[i.Name]

		if _, read := s.open[i.Name]; !read && !failed {
			reason = constant.StaleUnread
		}

		if reason != "" {
			result = append(
				result,
				fmt.Sprintf(constant.StaleFailFormat, i.Name, reason),
			)
		}
	}

	return join.Comma(result)
}
