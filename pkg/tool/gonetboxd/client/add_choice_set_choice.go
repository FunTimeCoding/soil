package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) AddChoiceSetChoice(
	x context.Context,
	name string,
	choice string,
) (client.ChoiceSet, error) {
	r, e := c.client.AddChoiceSetChoiceWithResponse(x, name, choice)

	if e != nil {
		return client.ChoiceSet{}, e
	}

	if r.JSON200 == nil {
		return client.ChoiceSet{}, refusal.New(
			"add choice set choice",
			r.HTTPResponse,
			r.Body,
		)
	}

	return *r.JSON200, nil
}
