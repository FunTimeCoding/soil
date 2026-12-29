package concern_client

import "github.com/funtimecoding/soil/pkg/web/requester"

func New() *Client {
	return &Client{requester: requester.NewAbsolute()}
}
