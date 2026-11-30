package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) CloseTab(context string) error {
	_, e := c.send(constant.LadybirdCloseMethod, request.NewTarget(context))

	return e
}
