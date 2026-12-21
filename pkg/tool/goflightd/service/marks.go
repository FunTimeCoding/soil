package service

import "github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"

func (s *Service) Marks(limit int) ([]mark.Mark, error) {
	return s.store.RecentMarks(limit)
}
