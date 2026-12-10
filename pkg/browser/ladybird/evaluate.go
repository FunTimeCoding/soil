package ladybird

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
)

func (c *Client) Evaluate(
	x context.Context,
	context string,
	expression string,
) (json.RawMessage, error) {
	return scriptResult(
		c.send(
			x,
			constant.LadybirdEvaluateMethod,
			request.NewEvaluate(context, expression),
		),
	)
}
