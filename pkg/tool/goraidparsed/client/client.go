package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/generated/client"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	client     *client.ClientWithResponses
	requester  *requester.Requester
	authorizer face.Authorizer
	base       *locator.Locator
	pool       *pool.Pool
}
