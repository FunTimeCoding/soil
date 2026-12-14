package provider_client

import (
	"authelia.com/provider/oauth2"
	"strings"
)

func (c *Client) GetResponseTypes() oauth2.Arguments {
	return strings.Split(c.Row.ResponseTypes, " ")
}
