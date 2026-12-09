package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (s *Service) RenamePasskey(
	userIdentifier string,
	identifier string,
	name string,
) error {
	found, e := s.store.RenamePasskey(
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
