package requester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unreadable_body"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
)

func (r *Requester) Bytes(
	x context.Context,
	q *request.Request,
) ([]byte, error) {
	response, e := r.Send(x, q)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(response.Body)
	result, f := io.ReadAll(response.Body)

	if f != nil {
		return nil, unreadable_body.New(
			f,
			"%s%s: body broke off",
			response.Request.URL.Host,
			response.Request.URL.Path,
		)
	}

	return result, nil
}
