package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (s *Service) ReconcileIssuer(x context.Context) error {
	r, e := s.store.Authority(x, s.vaultAuthority)

	if not_found.Is(e) {
		return nil
	}

	if e != nil {
		return e
	}

	if r.VaultKey == "" {
		return nil
	}

	f := s.vaultGuard.Attempt(
		x,
		func(y context.Context) error {
			return s.vault.ChooseAuthorityCertificate(
				y,
				client.AuthorityCertificate{Certificate: r.Certificate},
			)
		},
	)

	if not_found.Is(f) {
		return errors.Format(constant.VaultIssuerGone, r.Name)
	}

	return f
}
