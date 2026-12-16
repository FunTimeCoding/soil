package stopping

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/stopping/stopping_key"
	"net/http"
)

func Middleware(done <-chan struct{}) func(http.Handler) http.Handler {
	return func(n http.Handler) http.Handler {
		return http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				n.ServeHTTP(
					w,
					q.WithContext(
						context.WithValue(q.Context(), stopping_key.Key{}, done),
					),
				)
			},
		)
	}
}
