package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/stored_request"
)

func (s *Store) UpdateRefreshTokenSession(
	x context.Context,
	signature string,
	q oauth2.Requester,
) error {
	v, e := stored_request.New(signature, q)

	if e != nil {
		return e
	}

	r := s.database(x).Model(refresh_token.Stub()).
		Where("signature = ?", signature).
		Updates(
			map[string]any{
				"scopes":            v.Scopes,
				"granted_scopes":    v.GrantedScopes,
				"granted_audiences": v.GrantedAudiences,
				"session_data":      v.Session,
				"form_data":         v.Form,
				"request_time":      v.RequestTime,
			},
		)

	if r.Error != nil {
		return r.Error
	}

	if r.RowsAffected == 0 {
		return oauth2.ErrNotFound
	}

	return nil
}
