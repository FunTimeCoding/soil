package fritz

import (
	"context"
	"github.com/funtimecoding/soil/pkg/fritz/constant"
)

func (c *Client) wide(x context.Context, action string) ([]byte, error) {
	body, e := c.call(x, constant.PPPPath, constant.PPPService, action)

	if e == nil {
		return body, nil
	}

	return c.call(x, constant.InternetPath, constant.InternetService, action)
}
