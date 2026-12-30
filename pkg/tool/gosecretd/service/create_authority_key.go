package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/key_request"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
)

func (s *Service) CreateAuthorityKey(
	x context.Context,
	commonName string,
) (*key_request.Request, error) {
	if e := s.require(commonName, constant.CommonNameMissing); e != nil {
		return nil, e
	}

	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*key_request.Request, error) {
			return s.client.GenerateRequest(y, s.mount, commonName)
		},
	)
}
