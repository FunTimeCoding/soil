package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/iterm/screen"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) ReadScreen(
	x context.Context,
	identifier string,
) (*screen.Screen, error) {
	var result *screen.Screen

	if e := c.requester.Notation(
		request.Get(
			fmt.Sprintf("/sessions/%s/screen", identifier),
		).WithContext(x),
		&result,
	); e != nil {
		return screen.Stub(), fmt.Errorf("read screen: %w", e)
	}

	return result, nil
}
