package fritz

import (
	"context"
	"encoding/xml"
	"github.com/funtimecoding/soil/pkg/fritz/constant"
	"github.com/funtimecoding/soil/pkg/fritz/response"
)

func (c *Client) Prefix(x context.Context) (*response.Prefix, error) {
	body, e := c.wide(x, constant.PrefixAction)

	if e != nil {
		return nil, e
	}

	var result response.Prefix

	if f := xml.Unmarshal(body, &result); f != nil {
		return nil, f
	}

	return &result, nil
}
