package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
)

func (s *Service) PutAuthorityCertificate(
	x context.Context,
	certificate string,
) (*issuer.Issuer, error) {
	if e := s.require(certificate, constant.CertificateMissing); e != nil {
		return nil, e
	}

	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*issuer.Issuer, error) {
			return s.client.PutCertificate(y, s.mount, certificate)
		},
	)
}
