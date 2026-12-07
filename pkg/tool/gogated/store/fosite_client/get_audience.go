package fosite_client

import (
	"github.com/ory/fosite"
	"strings"
)

func (c *Client) GetAudience() fosite.Arguments {
	return strings.Fields(c.Row.Audiences)
}
