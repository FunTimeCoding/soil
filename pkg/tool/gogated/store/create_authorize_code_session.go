package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
)

func (s *Store) CreateAuthorizeCodeSession(
	x context.Context,
	code string,
	q oauth2.Requester,
) error {
	r, e := stored_request.New(code, q)

	if e != nil {
		return e
	}

	return s.database(x).Create(authorization_code.New(r)).Error
}
