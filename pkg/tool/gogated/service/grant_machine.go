package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"github.com/ory/fosite"
)

func (s *Service) GrantMachine(q fosite.AccessRequester) error {
	if !q.GetGrantTypes().ExactOne(constant.GrantClientCredentials) {
		return nil
	}

	if len(q.GetRequestedAudience()) == 0 {
		return fosite.ErrInvalidRequest.WithHint(constant.AudienceRequired)
	}

	session, okay := q.GetSession().(*token_session.Session)

	if !okay {
		return fosite.ErrServerError.WithHint("unexpected session type")
	}

	session.Subject = q.GetClient().GetID()
	session.ClientIdentifier = q.GetClient().GetID()

	for _, audience := range q.GetRequestedAudience() {
		q.GrantAudience(audience)
	}

	for _, scope := range q.GetRequestedScopes() {
		q.GrantScope(scope)
	}

	return nil
}
