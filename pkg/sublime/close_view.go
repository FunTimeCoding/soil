package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) CloseView(
	x context.Context,
	identifier int,
) error {
	r, e := c.requester.Send(
		request.New(
			http.MethodDelete,
			fmt.Sprintf("/views/%d", identifier),
		).WithContext(x),
	)

	if e != nil {
		return fmt.Errorf("close view: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
