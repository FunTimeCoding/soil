package stopping

import "net/http"

func Middleware(done <-chan struct{}) func(http.Handler) http.Handler {
	return func(n http.Handler) http.Handler {
		return http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				n.ServeHTTP(w, q.WithContext(WithDone(q.Context(), done)))
			},
		)
	}
}
