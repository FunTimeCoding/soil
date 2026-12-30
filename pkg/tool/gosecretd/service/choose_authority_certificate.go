package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
)

func (s *Service) ChooseAuthorityCertificate(
	x context.Context,
	certificate string,
) error {
	if e := s.require(certificate, constant.CertificateMissing); e != nil {
		return e
	}

	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.choose(y, certificate)
		},
	)
}
