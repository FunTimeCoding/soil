package basic

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/url"
)

func (c *Client) Post(
	x context.Context,
	path string,
	form url.Values,
) (json.RawMessage, error) {
	q := request.PostForm("", form)
	q.Locator = join.Empty(c.base, path)

	return c.send(x, q)
}
