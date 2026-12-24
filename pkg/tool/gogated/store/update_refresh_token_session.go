package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
)

func (s *Store) UpdateRefreshTokenSession(
	x context.Context,
	signature string,
	q oauth2.Requester,
) error {
	_, scopes, grantedScopes, grantedAudiences, session, form, requestTime, e := requesterColumns(
		q,
	)

	if e != nil {
		return e
	}

	r := s.database(x).Model(refresh_token.Stub()).
		Where("signature = ?", signature).
		Updates(
			map[string]any{
				"scopes":            scopes,
				"granted_scopes":    grantedScopes,
				"granted_audiences": grantedAudiences,
				"session_data":      session,
				"form_data":         form,
				"request_time":      requestTime,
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
