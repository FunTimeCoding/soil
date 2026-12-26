package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
)

func (s *Store) CreateOpenIDConnectSession(
	x context.Context,
	authorizeCode string,
	q oauth2.Requester,
) error {
	r, e := stored_request.New(authorizeCode, q)

	if e != nil {
		return e
	}

	return s.database(x).Create(open_identity_session.New(r)).Error
}
