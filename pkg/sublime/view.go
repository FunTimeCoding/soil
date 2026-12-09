package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/sublime/view"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) View(
	x context.Context,
	identifier int,
) (*view.View, error) {
	var result *view.View

	if e := c.requester.Notation(
		request.Get(fmt.Sprintf("/views/%d", identifier)).WithContext(x),
		&result,
	); e != nil {
		return view.Stub(), fmt.Errorf("read view: %w", e)
	}

	return result, nil
}
