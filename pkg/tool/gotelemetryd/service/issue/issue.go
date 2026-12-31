package issue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
)

func (s *Service) Issue(
	x context.Context,
	identifier uint,
) (*error_issue.Issue, error) {
	return s.store.Issue(x, identifier)
}
