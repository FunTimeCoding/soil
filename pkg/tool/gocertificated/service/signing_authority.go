package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
)

func (s *Service) signingAuthority(x context.Context, name string) (*certificate_authority.Authority, error) {
	r, e := s.store.Authority(x, name)

	if e != nil {
		return nil, e
	}

	return certificate_authority.New(r.Material()), nil
}
