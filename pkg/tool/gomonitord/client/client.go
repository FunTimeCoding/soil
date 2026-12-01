package client

import (
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/generated/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	client    *client.ClientWithResponses
	requester *requester.Requester
	base      *locator.Locator
	token     string
	pool      *pool.Pool
}
