package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
)

func New(
	host string,
	port int,
) *Client {
	return &Client{
		host:      host,
		port:      port,
		locator:   locator.New(host).Port(port).Scheme(webConstant.Socket).String(),
		requester: requester.New(locator.New(host).Port(port).Insecure()),
		scope:     cancel_scope.New(),
		targets:   make(map[string]context.Context),
	}
}
