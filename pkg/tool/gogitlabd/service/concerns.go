package service

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
)

func (s *Service) Concerns() *concern_report.Report {
	result := concern_report.New()
	result.Page = s.page

	for _, e := range s.StaleRequests() {
		result.Add(
			concern.New(
				constant.StaleRequest,
				e.Reference(),
				e.Request.Title,
				*e.Request.Create,
				e.Request.Link,
			),
		)
	}

	if reason := s.unreadReason(); reason != "" {
		result.Uncheck(constant.StaleRequest, reason)
	}

	return result
}
