package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Service) userName(
	x context.Context,
	subject string,
) string {
	if t := guard.AccessToken(x); t != "" && s.userDetail != nil {
		u, e := s.userDetail.UserDetail(x, t)

		if e == nil && u.Subject == subject && u.Name != "" {
			if s.known != nil {
				errors.LogOnError(s.known.Record(u))
			}

			return u.Name
		}
	}

	if s.known != nil {
		if n, e := s.known.Names(subject); e == nil && n[subject] != "" {
			return n[subject]
		}
	}

	return subject
}
