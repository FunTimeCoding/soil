package requester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) Exchange(
	x context.Context,
	q *request.Request,
) (*http.Response, error) {
	if e := r.wait(x); e != nil {
		return nil, e
	}

	h, e := r.build(x, q)

	if e != nil {
		return nil, e
	}

	result, f := r.client(q).Do(h)

	if f != nil {
		return nil, transportFailure(h, f)
	}

	return result, nil
}
