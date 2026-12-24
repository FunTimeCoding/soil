package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (s *Service) PlayerAttendance(x context.Context) ([]record.Attendance, error) {
	return s.store.PlayerAttendance(x, s.clock().AddDate(0, -1, 0))
}
