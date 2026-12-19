package refresh_token

import "time"

func New(
	signature string,
	requestIdentifier string,
	clientIdentifier string,
	authenticationSession string,
	scopes string,
	grantedScopes string,
	grantedAudiences string,
	session string,
	form string,
	requestTime time.Time,
) *RefreshToken {
	return &RefreshToken{
		Signature:             signature,
		RequestIdentifier:     requestIdentifier,
		ClientIdentifier:      clientIdentifier,
		AuthenticationSession: authenticationSession,
		Scopes:                scopes,
		GrantedScopes:         grantedScopes,
		GrantedAudiences:      grantedAudiences,
		Session:               session,
		Form:                  form,
		Active:                true,
		RequestTime:           requestTime,
	}
}
