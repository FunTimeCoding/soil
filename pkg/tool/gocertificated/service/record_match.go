package service

import (
	"context"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
)

func (s *Service) recordMatch(
	x context.Context,
	leaf *x509.Certificate,
) (*certificate_check.Match, error) {
	r, e := s.store.Certificate(x, leaf.SerialNumber.Text(constant.SerialBase))

	if not_found.Is(e) {
		return nil, nil
	}

	if e != nil {
		return nil, e
	}

	return certificate_check.NewMatch(
		r.Serial,
		r.Name,
		r.Kind,
		r.Issuer,
		r.Revoked,
		r.Published,
	), nil
}
