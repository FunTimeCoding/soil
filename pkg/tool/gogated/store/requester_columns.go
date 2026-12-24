package store

import (
	"authelia.com/provider/oauth2"
	"time"
)

func requesterColumns(
	r oauth2.Requester,
) (string, string, string, string, string, string, time.Time, error) {
	session, e := marshalSession(r.GetSession())

	return r.GetID(),
		marshalArguments(r.GetRequestedScopes()),
		marshalArguments(r.GetGrantedScopes()),
		marshalArguments(r.GetGrantedAudience()),
		session,
		marshalForm(r.GetRequestForm()),
		r.GetRequestedAt(),
		e
}
