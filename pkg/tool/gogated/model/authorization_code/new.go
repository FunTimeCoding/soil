package authorization_code

import "time"

func New(
	signature string,
	requestIdentifier string,
	clientIdentifier string,
	scopes string,
	grantedScopes string,
	grantedAudiences string,
	session string,
	form string,
	requestTime time.Time,
) *AuthorizationCode {
	return &AuthorizationCode{
		Signature:         signature,
		RequestIdentifier: requestIdentifier,
		ClientIdentifier:  clientIdentifier,
		Scopes:            scopes,
		GrantedScopes:     grantedScopes,
		GrantedAudiences:  grantedAudiences,
		Session:           session,
		Form:              form,
		Active:            true,
		RequestTime:       requestTime,
	}
}
