package token_session

import "authelia.com/provider/oauth2/handler/openid"

type Session struct {
	openid.DefaultSession
	AuthenticationSession string `json:"authentication_session"`
}
