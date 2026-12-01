package iterm

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (c *Client) SendText(
	identifier string,
	text string,
) error {
	r, e := c.requester.Send(
		request.New(
			http.MethodPost,
			fmt.Sprintf("/sessions/%s/send", identifier),
		).WithNotation(map[string]string{"text": text}),
	)

	if e != nil {
		return fmt.Errorf("send text: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
