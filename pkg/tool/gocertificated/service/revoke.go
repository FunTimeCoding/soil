package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Service) Revoke(x context.Context, serial string) (*record.Record, error) {
	existing, e := s.store.Certificate(x, serial)

	if e != nil {
		return nil, e
	}

	if existing.Revoked != nil {
		return nil, not_found.New(constant.SerialParameter, serial)
	}

	if f := s.store.Revoke(x, serial, s.clock()); f != nil {
		return nil, f
	}

	return s.store.Certificate(x, serial)
}
