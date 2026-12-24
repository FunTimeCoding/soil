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
	var held []*x509.Certificate

	for _, a := range authorities {
		m := a.Material().Certificate

		if constant.CertificateKind(a.Kind) == constant.KindRoot {
			roots.AddCert(m)
			rooted = true

			continue
		}

		held = append(held, m)
	}

	if !rooted {
		c.InternalFailure = constant.AuthorityMissing

		return nil
	}

	c.InternalVerified, c.InternalFailure = verified(
		chain,
		roots,
		held,
		serverName,
		s.clock(),
	)

	return nil
}
