package issue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/issue_count"
)

func (s *Service) Counts(x context.Context) ([]*issue_count.Count, error) {
	return s.store.IssueCounts(x)
}
