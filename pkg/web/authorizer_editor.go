package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/face"
	"net/http"
)

func AuthorizerEditor(a face.Authorizer) func(
	context.Context,
	*http.Request,
) error {
	return func(
		_ context.Context,
		q *http.Request,
	) error {
		return a.Authorize(q)
	}
}
