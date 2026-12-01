package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
)

func (c *Client) Listen(x context.Context) (io.ReadCloser, error) {
	r, e := c.requester.Exchange(
		request.Get(constant.StreamPath).WithContext(x),
	)

	if e != nil {
		return nil, e
	}

	if r.StatusCode != http.StatusOK {
		defer errors.LogClose(r.Body)
		b, f := io.ReadAll(r.Body)

		if f != nil {
			return nil, f
		}

		return nil, refusal.New(constant.StreamOperation, r, b)
	}

	return r.Body, nil
}
