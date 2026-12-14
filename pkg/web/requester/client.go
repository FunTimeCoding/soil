package requester

import (
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
)

func (r *Requester) client(q *request.Request) *http.Client {
	if !q.Halting {
		return r.poolClient
	}

	result := *r.poolClient
	result.CheckRedirect = func(
		*http.Request,
		[]*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	return &result
}
