package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"time"
)

func (s *Store) SetOpenIDConnectNonceUsed(
	x context.Context,
	clientIdentifier string,
	nonce string,
	expireTime time.Time,
) error {
	fresh, e := s.markUsed(
		x,
		used_nonce.New(clientIdentifier, nonce, expireTime),
	)

	if e != nil {
		return e
	}

	if !fresh {
		return oauth2.ErrOpenIDConnectNonceReused
	}

	return nil
}
