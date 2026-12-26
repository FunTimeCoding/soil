package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
)

func (s *Store) CreateRefreshTokenSession(
	x context.Context,
	signature string,
	_ string,
	q oauth2.Requester,
) error {
	r, e := stored_request.New(signature, q)

	if e != nil {
		return e
	}

	return s.database(x).Create(
		refresh_token.New(
			r,
			token_session.AuthenticationSession(q.GetSession()),
		),
	).Error
}
