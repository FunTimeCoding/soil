package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"time"
)

func (s *Store) SetOpenIDConnectNonceUsed(
	_ context.Context,
	clientIdentifier string,
	nonce string,
	expiresAt time.Time,
) error {
	fresh, e := s.markUsed(used_nonce.New(clientIdentifier, nonce, expiresAt))

	if e != nil {
		return e
	}

	if !fresh {
		return oauth2.ErrOpenIDConnectNonceReused
	}

	return nil
}
