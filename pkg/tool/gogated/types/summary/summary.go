package summary

import "time"

type Summary struct {
	Identifier              string    `json:"identifier"`
	RedirectLocator         []string  `json:"redirect_locator"`
	Scope                   []string  `json:"scope"`
	GrantType               []string  `json:"grant_type"`
	ResponseType            []string  `json:"response_type"`
	TokenEndpointAuthMethod string    `json:"token_endpoint_auth_method"`
	Public                  bool      `json:"public"`
	CreateTime              time.Time `json:"create_time"`
}
