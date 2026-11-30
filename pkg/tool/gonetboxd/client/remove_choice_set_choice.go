package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) RemoveChoiceSetChoice(
	x context.Context,
	name string,
	choice string,
) (client.ChoiceSet, error) {
	r, e := c.client.RemoveChoiceSetChoiceWithResponse(x, name, choice)

	if e != nil {
		return client.ChoiceSet{}, e
	}

	if r.JSON200 == nil {
		return client.ChoiceSet{}, refusal.New(
			"remove choice set choice",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
