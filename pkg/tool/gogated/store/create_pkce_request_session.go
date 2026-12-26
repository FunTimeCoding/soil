package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/proof_key"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
)

func (s *Store) CreatePKCERequestSession(
	x context.Context,
	signature string,
	q oauth2.Requester,
) error {
	r, e := stored_request.New(signature, q)

	if e != nil {
		return e
	}

	return s.database(x).Create(proof_key.New(r)).Error
}
