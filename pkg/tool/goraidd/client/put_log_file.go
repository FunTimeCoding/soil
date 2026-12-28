package client

import (
	"context"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"io"
	"net/http"
)

func (c *Client) PutLogFile(
	x context.Context,
	name string,
	body io.Reader,
) error {
	r, e := c.client.PutLogFileWithBodyWithResponse(
		x,
		name,
		webConstant.Octets,
		body,
	)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusCreated {
		return refusal.New("put log file", r.HTTPResponse, r.Body)
	}

	return nil
}
