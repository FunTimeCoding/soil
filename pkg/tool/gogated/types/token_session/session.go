package token_session

import "github.com/ory/fosite/handler/openid"

type Session struct {
	openid.DefaultSession
	AuthenticationSession string `json:"authentication_session"`
	ClientIdentifier      string `json:"client_identifier"`
}
