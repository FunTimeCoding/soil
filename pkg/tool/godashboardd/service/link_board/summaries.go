package link_board

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/summary"
)

func (s *Service) Summaries(x context.Context) ([]summary.Summary, error) {
	return s.store.Summaries(x)
}
