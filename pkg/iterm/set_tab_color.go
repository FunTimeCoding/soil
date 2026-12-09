package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) SetTabColor(
	x context.Context,
	sessionIdentifier string,
	red int,
	green int,
	blue int,
) error {
	r, e := c.requester.Send(
		request.New(
			http.MethodPost,
			fmt.Sprintf("/sessions/%s/color", sessionIdentifier),
		).
			WithContext(x).
			WithNotation(
				map[string]int{"red": red, "green": green, "blue": blue},
			),
	)

	if e != nil {
		return fmt.Errorf("set tab color: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
