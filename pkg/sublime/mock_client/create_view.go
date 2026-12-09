package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (c *Client) CreateView(
	_ context.Context,
	title string,
	content string,
	syntax string,
) (*view.View, error) {
	if c.Failure != nil {
		return view.Stub(), c.Failure
	}

	v := view.Stub()
	v.Identifier = c.nextIdentifier
	v.Title = title
	v.Text = content
	v.Syntax = syntax
	c.nextIdentifier++
	c.views = append(c.views, v)

	return v, nil
}
