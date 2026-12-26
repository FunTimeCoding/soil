package stored_request

import "authelia.com/provider/oauth2"

func New(
	signature string,
	q oauth2.Requester,
) (*Request, error) {
	session, e := marshalSession(q.GetSession())

	if e != nil {
		return nil, e
	}

	var clientIdentifier string

	if c := q.GetClient(); c != nil {
		clientIdentifier = c.GetID()
	}

	return &Request{
		Signature:         signature,
		RequestIdentifier: q.GetID(),
		ClientIdentifier:  clientIdentifier,
		Scopes:            marshalArguments(q.GetRequestedScopes()),
		GrantedScopes:     marshalArguments(q.GetGrantedScopes()),
		GrantedAudiences:  marshalArguments(q.GetGrantedAudience()),
		Session:           session,
		Form:              marshalForm(q.GetRequestForm()),
		Active:            true,
		RequestTime:       q.GetRequestedAt(),
	}, nil
}
