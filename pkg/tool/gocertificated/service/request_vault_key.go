package service

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (s *Service) requestVaultKey(
	x context.Context,
	b *server.AuthorityRequestBody,
	q *authority_request.Request,
) (*authority_request.Request, error) {
	if text(b.Request) != "" {
		return nil, validation.New(constant.RequestGiven, b.Name)
	}

	if text(b.CommonName) == "" {
		return nil, validation.New(
			constant.FieldRequired,
			constant.CommonNameLabel,
		)
	}

	r, e := peer.GuardedWrite(
		x,
		s.vaultGuard,
		func(y context.Context) (*client.AuthorityKey, error) {
			return s.vault.CreateAuthorityKey(
				y,
				client.AuthorityKeyBody{CommonName: *b.CommonName},
			)
		},
	)

	if e != nil {
		return nil, e
	}

	q.CommonName = *b.CommonName
	q.Text = r.Request
	q.VaultKey = r.Key

	if f := s.store.CreateAuthorityRequest(x, *q); f != nil {
		return nil, errors.Join(f, s.deleteVaultKey(x, r.Key))
	}

	return q, nil
}
