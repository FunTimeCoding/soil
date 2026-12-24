package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/store/claim"
)

func (s *Service) Claims(x context.Context) ([]*claim.Claim, error) {
	return s.store.Claims(x)
}
