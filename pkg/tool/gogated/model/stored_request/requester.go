package stored_request

import "authelia.com/provider/oauth2"

func (r *Request) Requester(
	s oauth2.Session,
	clients func(string) (oauth2.Client, error),
) (oauth2.Requester, error) {
	c, e := clients(r.ClientIdentifier)

	if e != nil {
		return nil, e
	}

	v, f := unmarshalForm(r.Form)

	if f != nil {
		return nil, f
	}

	u, g := unmarshalSession(r.Session, s)

	if g != nil {
		return nil, g
	}

	return &oauth2.Request{
		ID:              r.RequestIdentifier,
		RequestedAt:     r.RequestTime,
		Client:          c,
		RequestedScope:  unmarshalArguments(r.Scopes),
		GrantedScope:    unmarshalArguments(r.GrantedScopes),
		GrantedAudience: unmarshalArguments(r.GrantedAudiences),
		Form:            v,
		Session:         u,
	}, nil
}
