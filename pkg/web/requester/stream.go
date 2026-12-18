package requester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unreadable_body"
	"github.com/funtimecoding/soil/pkg/web/requester/body_reader"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
)

func (r *Requester) Stream(
	x context.Context,
	q *request.Request,
	w io.Writer,
) (int64, error) {
	response, e := r.Send(x, q)

	if e != nil {
		return 0, e
	}

	defer errors.LogClose(response.Body)
	body := body_reader.New(response.Body)
	result, f := io.Copy(w, body)

	if body.Failure() != nil {
		return result, unreadable_body.New(
			body.Failure(),
			"%s%s: body broke off",
			response.Request.URL.Host,
			response.Request.URL.Path,
		)
	}

	return result, f
}
