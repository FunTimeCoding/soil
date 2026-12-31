package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (s *Service) depositCertificate(
	x context.Context,
	q *authority_request.Request,
	certificate string,
) error {
	if s.vault == nil {
		return not_configured.Format(constant.VaultMissing, q.Name)
	}

	stored, e := peer.GuardedWrite(
		x,
		s.vaultGuard,
		func(y context.Context) (*client.AuthorityCertificateKey, error) {
			return s.vault.PutAuthorityCertificate(
				y,
				client.AuthorityCertificate{Certificate: certificate},
			)
		},
	)

	if e != nil {
		return e
	}

	if stored.Key != q.VaultKey {
		return validation.New(constant.VaultKeyGone, q.Name)
	}

	return nil
}
