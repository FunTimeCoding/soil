package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) ProvideBlank(identifier string) error {
	_, e := c.send(
		constant.LadybirdProvideMethod,
		request.NewProvided(identifier),
	)

	return e
}
