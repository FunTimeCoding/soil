package login

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"time"
)

func (s *Client) Status(x context.Context) (string, time.Time, error) {
	unlock, e := refresh_token.Lock(s.directory)

	if e != nil {
		return "", time.Time{}, e
	}

	t, e := refresh_token.Refresh(
		context.WithoutCancel(x),
		s.pool.ExchangeClient(),
		s.issuer,
		s.tokenLocator,
		s.client,
		s.store,
		"",
	)
	unlock()

	if e != nil {
		return "", time.Time{}, e
	}

	return s.identity(x, t)
}
