package issue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
)

func (s *Service) Issues(x context.Context) ([]*error_issue.Issue, error) {
	return s.store.Issues(x)
}
