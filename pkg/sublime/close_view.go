package sublime

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) CloseView(identifier int) error {
	r, e := c.requester.Send(
		request.New(http.MethodDelete, fmt.Sprintf("/views/%d", identifier)),
	)

	if e != nil {
		return fmt.Errorf("close view: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
