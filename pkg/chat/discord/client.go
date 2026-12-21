package discord

import (
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

type Client struct {
	host     string
	insecure bool
	token    string
	verbose  bool
	pool     *pool.Pool
	client   rest.Rest
}
