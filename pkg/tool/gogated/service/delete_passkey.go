package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (s *Service) DeletePasskey(
	x context.Context,
	userIdentifier string,
	identifier string,
) error {
	found, e := s.store.DeletePasskey(x, userIdentifier, identifier)

	if e != nil {
		return e
	}

	if !found {
		return not_found.New(constant.PasskeyKind, identifier)
	}

	return nil
}
