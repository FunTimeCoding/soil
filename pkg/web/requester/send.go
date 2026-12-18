package requester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
)

func (r *Requester) Send(
	x context.Context,
	q *request.Request,
) (*http.Response, error) {
	renewed := false

	for attempt := 0; ; attempt++ {
		if e := r.wait(x); e != nil {
			return nil, e
		}

		h, e := r.build(x, q)

		if e != nil {
			return nil, e
		}

		response, e := r.client(q).Do(h)
		retry := q.Idempotent() && attempt < constant.Retries &&
			x.Err() == nil

		if e != nil {
			if retry && healable(e) {
				if f := pause(x, r.delay(attempt, nil)); f != nil {
					return nil, f
				}

				continue
			}

			return nil, transportFailure(h, e)
		}

		if succeeded(response.StatusCode) || q.Unchanged(response.StatusCode) {
			return response, nil
		}

		body, f := io.ReadAll(
			io.LimitReader(response.Body, constant.MaximumRefusal),
		)

		if f != nil {
			body = nil
		}

		errors.LogClose(response.Body)

		if response.StatusCode == http.StatusUnauthorized && !renewed {
			again, f := r.renew(h, response)

			if f != nil {
				return nil, f
			}

			if again {
				renewed = true

				continue
			}
		}

		if retry && transient(response.StatusCode) {
			if g := pause(x, r.delay(attempt, response)); g != nil {
				return nil, g
			}

			continue
		}

		return nil, r.refuse(q, h, response, body)
	}
}
