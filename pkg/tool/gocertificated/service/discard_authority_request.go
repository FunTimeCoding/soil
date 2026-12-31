package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func (s *Service) DiscardAuthorityRequest(
	x context.Context,
	name string,
) error {
	q, e := s.store.AuthorityRequest(x, name)

	if e != nil {
		return e
	}

	if q.VaultKey != "" {
		if s.vault == nil {
			return not_configured.Format(constant.VaultMissing, name)
		}

		if f := s.deleteVaultKey(x, q.VaultKey); f != nil {
			return f
		}
	}

	return s.store.DiscardAuthorityRequest(x, name)
}
