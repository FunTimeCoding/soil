package stopping

import (
	"context"
	"net/http"
)

func Cancel(n http.Handler) http.Handler {
	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			done := Done(q.Context())

			if done == nil {
				n.ServeHTTP(w, q)

				return
			}

			c, cancel := context.WithCancel(q.Context())
			defer cancel()
			go func() {
				select {
				case <-done:
					cancel()
				case <-c.Done():
				}
			}()
			n.ServeHTTP(w, q.WithContext(c))
		},
	)
}
