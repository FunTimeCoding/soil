package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (s *Service) RenamePasskey(
	x context.Context,
	userIdentifier string,
	identifier string,
	name string,
) error {
	found, e := s.store.RenamePasskey(
		x,
		userIdentifier,
		identifier,
		passkeyName(name),
	)

	if e != nil {
		return e
	}

	if !found {
		return not_found.New(constant.PasskeyKind, identifier)
	}

	return nil
}
