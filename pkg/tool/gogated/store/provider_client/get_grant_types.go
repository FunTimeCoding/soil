package provider_client

import (
	"authelia.com/provider/oauth2"
	"strings"
)

func (c *Client) GetGrantTypes() oauth2.Arguments {
	return strings.Split(c.Row.GrantTypes, " ")
}
