package requester

import (
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) clientFor(q *request.Request) *http.Client {
	if !q.Halting {
		return r.client
	}

	result := *r.client
	result.CheckRedirect = func(
		*http.Request,
		[]*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &result
}
