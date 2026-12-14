package provider_client

import (
	"authelia.com/provider/oauth2"
	"strings"
)

func (c *Client) GetScopes() oauth2.Arguments {
	return strings.Split(c.Row.Scopes, " ")
}
