package client

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"time"
)

type Client struct {
	generated  *client.ClientWithResponses
	requester  *requester.Requester
	base       string
	authorizer face.Authorizer
	pool       *pool.Pool
	long       bool
	untrusted  bool
	timeout    time.Duration
}
