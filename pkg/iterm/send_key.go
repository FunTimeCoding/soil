package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) SendKey(
	x context.Context,
	identifier string,
	key string,
) error {
	r, e := c.requester.Send(
		request.New(
			http.MethodPost,
			fmt.Sprintf("/sessions/%s/key", identifier),
		).WithContext(x).WithNotation(map[string]string{"key": key}),
	)

	if e != nil {
		return fmt.Errorf("send key: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
