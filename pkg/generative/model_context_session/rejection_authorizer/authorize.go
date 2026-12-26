package rejection_authorizer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/credential_rejection"
	"net/http"
)

func (a *Authorizer) Authorize(
	_ context.Context,
	q *http.Request,
	r *http.Response,
) error {
	errors.PanicClose(r.Body)

	return credential_rejection.New(q.URL.Redacted(), r.StatusCode)
}
