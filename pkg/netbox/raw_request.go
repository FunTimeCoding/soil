package netbox

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) rawRequest(
	x context.Context,
	method string,
	path string,
	body any,
	result any,
) error {
	q := request.Absolute(
		join.Empty(c.client.GetConfig().Servers[0].URL, path),
	).
		WithMethod(method).
		WithHeader(webConstant.ContentType, webConstant.Object).
		WithContext(x)

	if body != nil {
		encoded, e := json.Marshal(body)

		if e != nil {
			return e
		}

		q.WithBody(webConstant.Object, encoded)
	}

	content, e := c.requester.Bytes(q)

	if e != nil {
		return e
	}

	if result == nil || len(content) == 0 {
		return nil
	}

	return json.Unmarshal(content, result)
}
