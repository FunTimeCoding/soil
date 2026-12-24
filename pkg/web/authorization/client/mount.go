package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (c *Client) Mount(g *guard.Mux) {
	g.WithSession(c.Require)
	g.WithFreshSession(c.RequireFresh)
	g.WithAuthenticated(
		func(hook func(context.Context, *signed_user.User) error) {
			c.WithAuthenticated(hook)
		},
	)
	g.Open(route.Get(c.loginPath), c.Login)
	g.Open(route.Get(constant.CallbackPath), c.Callback)
	g.Open(route.Get(constant.LogoutPath), c.Logout)
}
