package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
)

func (s *Store) CreateAccessTokenSession(
	x context.Context,
	signature string,
	q oauth2.Requester,
) error {
	r, e := stored_request.New(signature, q)

	if e != nil {
		return e
	}

	return s.database(x).Create(access_token.New(r)).Error
}
