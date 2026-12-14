package store

import (
	"authelia.com/provider/oauth2"
	"time"
)

func toRequester(
	r oauth2.Requester,
) (string, string, string, string, string, string, time.Time) {
	return r.GetID(),
		marshalArguments(r.GetRequestedScopes()),
		marshalArguments(r.GetGrantedScopes()),
		marshalArguments(r.GetGrantedAudience()),
		marshalSession(r.GetSession()),
		marshalForm(r.GetRequestForm()),
		r.GetRequestedAt()
}
