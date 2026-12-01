package n8n

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Get(path string) string {
	result, e := c.requester.Bytes(request.Get(path))
	errors.PanicOnError(e)

	return string(result)
}
