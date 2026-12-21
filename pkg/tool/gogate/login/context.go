package login

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
)

func (s *Client) context(x context.Context) context.Context {
	return oidc.ClientContext(x, s.pool.ExchangeClient())
}
