package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	context    context.Context
	client     *client.ClientWithResponses
	requester  *requester.Requester
	authorizer face.Authorizer
	pool       *pool.Pool
	base       *locator.Locator
}
