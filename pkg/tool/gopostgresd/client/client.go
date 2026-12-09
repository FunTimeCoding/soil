package client

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	authorizer face.Authorizer
	client     *client.ClientWithResponses
	requester  *requester.Requester
	base       *locator.Locator
	pool       *pool.Pool
	long       bool
}
