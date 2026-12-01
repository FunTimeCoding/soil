package requester

import (
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) Exchange(q *request.Request) (*http.Response, error) {
	if e := r.wait(q); e != nil {
		return nil, e
	}

	h, e := r.build(q)

	if e != nil {
		return nil, e
	}

	result, f := r.clientFor(q).Do(h)

	if f != nil {
		return nil, transportFailure(h, f)
	}

	return result, nil
}
