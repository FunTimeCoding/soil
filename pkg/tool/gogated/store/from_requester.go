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
	requestTime time.Time,
	s oauth2.Session,
	clientGetter func(string) (oauth2.Client, error),
) (oauth2.Requester, error) {
	c, e := clientGetter(clientIdentifier)

	if e != nil {
		return nil, e
	}

	v, f := unmarshalForm(form)

	if f != nil {
		return nil, f
	}

	u, g := unmarshalSession(session, s)

	if g != nil {
		return nil, g
	}

	return &oauth2.Request{
		ID:              requestIdentifier,
		RequestedAt:     requestTime,
		Client:          c,
		RequestedScope:  unmarshalArguments(scopes),
		GrantedScope:    unmarshalArguments(grantedScopes),
		GrantedAudience: unmarshalArguments(grantedAudiences),
		Form:            v,
		Session:         u,
	}, nil
}
