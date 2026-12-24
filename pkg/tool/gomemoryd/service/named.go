package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
)

func (s *Service) named(
	x context.Context,
	scope string,
	name string,
) bool {
	if scope == constant.DefaultScope {
		scope = ""
	}

	found, e := s.store.MemoryNamed(x, scope, name)

	return e == nil && found
}
