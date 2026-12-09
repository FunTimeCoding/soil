package iterm

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) SetTabTitle(
	x context.Context,
	tabIdentifier string,
	title string,
) error {
	r, e := c.requester.Send(
		request.New(
			http.MethodPost,
			fmt.Sprintf("/tabs/%s/title", tabIdentifier),
		).WithContext(x).WithNotation(map[string]string{"title": title}),
	)

	if e != nil {
		return fmt.Errorf("set tab title: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
