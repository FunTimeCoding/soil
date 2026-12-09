package band

import (
	"context"
	"encoding/xml"
	"github.com/funtimecoding/soil/pkg/band/constant"
)

func get[T any](
	x context.Context,
	c *Client,
	resource string,
) (*T, error) {
	body, e := c.call(x, constant.GetAction, resource, "", "")

	if e != nil {
		return nil, e
	}

	var result T

	if f := xml.Unmarshal(body, &result); f != nil {
		return nil, f
	}

	return &result, nil
}
