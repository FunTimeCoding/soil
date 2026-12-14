package store

import (
	"authelia.com/provider/oauth2"
	"time"
)

func fromRequester(
	requestIdentifier string,
	clientIdentifier string,
	scopes string,
	grantedScopes string,
	grantedAudiences string,
	session string,
	form string,
	requestedAt time.Time,
	s oauth2.Session,
	clientGetter func(string) (oauth2.Client, error),
) (oauth2.Requester, error) {
	c, e := clientGetter(clientIdentifier)

	if e != nil {
		return nil, e
	}

	return &oauth2.Request{
		ID:              requestIdentifier,
		RequestedAt:     requestedAt,
		Client:          c,
		RequestedScope:  unmarshalArguments(scopes),
		GrantedScope:    unmarshalArguments(grantedScopes),
		GrantedAudience: unmarshalArguments(grantedAudiences),
		Form:            unmarshalForm(form),
		Session:         unmarshalSession(session, s),
	}, nil
}
