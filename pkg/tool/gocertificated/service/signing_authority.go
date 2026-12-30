package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
)

func (s *Service) signingAuthority(x context.Context, name string) (*certificate_authority.Authority, error) {
	r, e := s.store.Authority(x, name)

	if e != nil {
		return nil, e
	}

	result := certificate_authority.New(r.Material())

	if !result.HoldsKey() {
		return nil, validation.New(constant.AuthorityKeyAbsent, name)
	}

	return result, nil
}
