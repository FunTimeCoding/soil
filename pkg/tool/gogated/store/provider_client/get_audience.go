package provider_client

import (
	"authelia.com/provider/oauth2"
	"strings"
)

func (c *Client) GetAudience() oauth2.Arguments {
	return strings.Fields(c.Row.Audiences)
}
