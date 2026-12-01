package band

import (
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	base      string
	requester *requester.Requester
	pool      *pool.Pool
}
