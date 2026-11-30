package discord

import (
	"context"
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	context  context.Context
	host     string
	insecure bool
	token    string
	verbose  bool
	pool     *pool.Pool
	client   rest.Rest
}
