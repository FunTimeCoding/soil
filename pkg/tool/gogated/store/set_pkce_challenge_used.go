package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"time"
)

func (s *Store) SetPKCEChallengeUsed(
	_ context.Context,
	clientIdentifier string,
	challenge string,
	expiresAt time.Time,
) error {
	fresh, e := s.markUsed(
		used_challenge.New(clientIdentifier, challenge, expiresAt),
	)

	if e != nil {
		return e
	}

	if !fresh {
		return oauth2.ErrPKCEChallengeReused
	}

	return nil
}
