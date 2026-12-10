package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/response"
)

func (c *Client) CreateLink(
	x context.Context,
	l string,
	title string,
	listIdentifier int,
	tags []string,
) (*link.Link, error) {
	body := map[string]any{
		"url":         l,
		"title":       title,
		"description": "",
		"lists":       []int{listIdentifier},
		"tags":        tags,
		"visibility":  3,
	}
	var r response.Link

	if e := c.basic.Post(x, "links", body, &r); e != nil {
		return nil, e
	}

	return c.UpdateLink(
		x,
		r.Identifier,
		map[string]any{
			"url":   l,
			"lists": []int{listIdentifier},
			"tags":  tags,
		},
	)
}
