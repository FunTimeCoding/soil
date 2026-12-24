package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
)

func (s *Service) Marks(x context.Context, limit int) ([]mark.Mark, error) {
	return s.store.RecentMarks(x, limit)
}
