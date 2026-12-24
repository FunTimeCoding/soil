package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"time"
)

func (s *Store) SetPKCEChallengeUsed(
	x context.Context,
	clientIdentifier string,
	challenge string,
	expireTime time.Time,
) error {
	fresh, e := s.markUsed(
		x,
		used_challenge.New(clientIdentifier, challenge, expireTime),
	)

	if e != nil {
		return e
	}

	if !fresh {
		return oauth2.ErrPKCEChallengeReused
	}

	return nil
}
