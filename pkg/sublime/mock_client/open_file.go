package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (c *Client) OpenFile(
	_ context.Context,
	path string,
) (*view.View, error) {
	if c.Failure != nil {
		return view.Stub(), c.Failure
	}

	v := view.Stub()
	v.Identifier = c.nextIdentifier
	v.FilePath = path
	c.nextIdentifier++
	c.views = append(c.views, v)

	return v, nil
}
