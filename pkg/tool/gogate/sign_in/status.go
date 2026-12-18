package sign_in

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/refresh_token"
	"time"
)

func (s *SignIn) Status(x context.Context) (string, time.Time, error) {
	p, e := s.ensureProvider(x)

	if e != nil {
		return "", time.Time{}, e
	}

	unlock, e := refresh_token.Lock(s.directory)

	if e != nil {
		return "", time.Time{}, e
	}

	t, e := refresh_token.Refresh(
		context.WithoutCancel(x),
		s.pool.Client(),
		s.issuer,
		p.Endpoint().TokenURL,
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
