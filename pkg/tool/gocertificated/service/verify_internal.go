package service

import (
	"context"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
)

func (s *Service) verifyInternal(
	x context.Context,
	c *certificate_check.Check,
	chain []*x509.Certificate,
	serverName string,
) error {
	authorities, e := s.store.Authorities(x)

	if e != nil {
		return e
	}

	roots := x509.NewCertPool()
	rooted := false

	for _, a := range authorities {
		if constant.CertificateKind(a.Kind) == constant.KindRoot {
			roots.AddCert(a.Material().Certificate)
			rooted = true
		}
	}

	if !rooted {
		c.InternalFailure = constant.AuthorityMissing

		return nil
	}

	c.InternalVerified, c.InternalFailure = verified(
		chain,
		roots,
		serverName,
		s.clock(),
	)

	return nil
}
