package ladybird

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) CallFunction(
	x context.Context,
	context string,
	declaration string,
	arguments ...any,
) (json.RawMessage, error) {
	return scriptResult(
		c.send(
			x,
			constant.LadybirdCallMethod,
			request.NewCall(context, declaration, arguments),
		),
	)
}
