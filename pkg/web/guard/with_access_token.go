package guard

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/guard/access_token_key"
	"net/http"
)

func WithAccessToken(
	q *http.Request,
	token string,
) *http.Request {
	return q.WithContext(
		context.WithValue(q.Context(), access_token_key.Key{}, token),
	)
}
