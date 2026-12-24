package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (s *Service) PlayerDetail(x context.Context, account string) ([]record.PlayerRaid, error) {
	return s.store.PlayerDetail(x, account)
}
