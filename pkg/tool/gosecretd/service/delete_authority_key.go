package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"strings"
)

func (s *Service) DeleteAuthorityKey(
	x context.Context,
	key string,
) error {
	if e := s.require(key, constant.KeyMissing); e != nil {
		return e
	}

	if strings.ContainsAny(key, constant.PathSign) {
		return validation.New(constant.KeyMalformed)
	}

	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.client.DeleteKey(y, s.mount, key)
		},
	)
}
