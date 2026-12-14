package service

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
)

func (s *Service) GrantMachine(q oauth2.AccessRequester) error {
	if !q.GetGrantTypes().ExactOne(constant.GrantClientCredentials) {
		return nil
	}

	if len(q.GetRequestedAudience()) == 0 {
		return oauth2.ErrInvalidRequest.WithHint(constant.AudienceRequired)
	}

	session, okay := q.GetSession().(*token_session.Session)

	if !okay {
		return oauth2.ErrServerError.WithHint("unexpected session type")
	}

	session.Subject = q.GetClient().GetID()

	for _, audience := range q.GetRequestedAudience() {
		q.GrantAudience(audience)
	}

	for _, scope := range q.GetRequestedScopes() {
		q.GrantScope(scope)
	}

	return nil
}
