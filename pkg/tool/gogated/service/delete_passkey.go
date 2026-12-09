package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (s *Service) DeletePasskey(
	userIdentifier string,
	identifier string,
) error {
	found, e := s.store.DeletePasskey(userIdentifier, identifier)

	if e != nil {
		return e
	}

	if !found {
		return not_found.New(constant.PasskeyKind, identifier)
	}

	return nil
}
